package proxy_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/packages/logger"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/middleware"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/proxy"
)

func TestGatewayToAuthService_EndToEndRoutingAndJWTPreValidation(t *testing.T) {
	sharedJWTSecret := "e2e_shared_gateway_and_auth_jwt_secret_key_32b"

	// Upstream Auth Service Server
	authMux := http.NewServeMux()
	authMux.HandleFunc("POST /api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Gateway-Proxy") != "OmniFlow-Edge" {
			t.Errorf("expected X-Gateway-Proxy header from gateway")
		}
		resp := commondto.NewSuccessResponse("tenant registered via gateway", map[string]string{
			"tenant_id": "tnt-e2e-01",
			"owner_id":  "usr-e2e-01",
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusCreated, resp)
	})

	authMux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now().UTC()
		accessToken, err := middleware.SignHS256Token(middleware.JWTClaims{
			JTI:      "jti-e2e-01",
			Sub:      "usr-e2e-01",
			TenantID: "tnt-e2e-01",
			OutletID: "out-e2e-01",
			Role:     "OWNER",
			Iat:      now.Unix(),
			Exp:      now.Add(15 * time.Minute).Unix(),
		}, sharedJWTSecret)
		if err != nil {
			t.Fatalf("failed to sign token: %v", err)
		}

		resp := commondto.NewSuccessResponse("login success", map[string]string{
			"access_token": accessToken,
			"token_type":   "Bearer",
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	authMux.HandleFunc("GET /api/v1/auth/profile", func(w http.ResponseWriter, r *http.Request) {
		// Pastikan gateway telah menyuntikkan klaim yang terverifikasi ke dalam header upstream
		resp := commondto.NewSuccessResponse("profile loaded", map[string]string{
			"user_id":   r.Header.Get("X-User-ID"),
			"tenant_id": r.Header.Get("X-Tenant-ID"),
			"outlet_id": r.Header.Get("X-Outlet-ID"),
			"role":      r.Header.Get("X-User-Role"),
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusOK, resp)
	})

	upstreamAuth := httptest.NewServer(authMux)
	defer upstreamAuth.Close()

	// Setup API Gateway Server pointing AuthServiceURL to upstreamAuth.URL
	log := logger.New(logger.Config{
		ServiceName: "gateway-e2e-test",
		Environment: "test",
		Level:       "error",
		Format:      "json",
	})

	gwCfg := config.Config{
		ServiceName:         "gateway-service",
		JWTSecret:           sharedJWTSecret,
		AuthServiceURL:      upstreamAuth.URL,
		InventoryServiceURL: "http://127.0.0.1:18082",
		OrderServiceURL:     "http://127.0.0.1:18083",
		PaymentServiceURL:   "http://127.0.0.1:18084",
		AnalyticsServiceURL: "http://127.0.0.1:18085",
	}

	rt, err := proxy.NewRouter(gwCfg, log)
	if err != nil {
		t.Fatalf("failed to create gateway router: %v", err)
	}

	gwMux := http.NewServeMux()
	rt.Register(gwMux)

	limiter := middleware.NewIPRateLimiter(100, 100)
	gwHandler := middleware.CORS([]string{"*"})(
		limiter.Middleware(
			middleware.JWTPreAuth(gwCfg.JWTSecret, nil)(gwMux),
		),
	)

	gatewayServer := httptest.NewServer(gwHandler)
	defer gatewayServer.Close()

	client := gatewayServer.Client()

	// 1. Public Endpoint: POST /api/v1/auth/register harus diteruskan tanpa perlu Bearer token
	regRes, err := client.Post(gatewayServer.URL+"/api/v1/auth/register", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatalf("gateway register request failed: %v", err)
	}
	defer regRes.Body.Close()
	if regRes.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created from /api/v1/auth/register via gateway, got %d", regRes.StatusCode)
	}

	// 2. Public Endpoint: POST /api/v1/auth/login mengembalikan JWT token
	loginRes, err := client.Post(gatewayServer.URL+"/api/v1/auth/login", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatalf("gateway login request failed: %v", err)
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK from /api/v1/auth/login via gateway, got %d", loginRes.StatusCode)
	}

	var loginEnv commondto.APIResponse[map[string]string]
	if err := json.NewDecoder(loginRes.Body).Decode(&loginEnv); err != nil {
		t.Fatalf("decode login response failed: %v", err)
	}
	accessToken := loginEnv.Data["access_token"]

	// 3. Protected Endpoint: GET /api/v1/auth/profile tanpa token harus ditolak oleh Gateway (401)
	unauthRes, err := client.Get(gatewayServer.URL + "/api/v1/auth/profile")
	if err != nil {
		t.Fatalf("gateway unauthenticated profile request failed: %v", err)
	}
	defer unauthRes.Body.Close()
	if unauthRes.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized at gateway edge, got %d", unauthRes.StatusCode)
	}

	// 4. Protected Endpoint: GET /api/v1/auth/profile dengan Bearer token harus menyuntikkan header X-Tenant-ID & X-User-Role
	profReq, _ := http.NewRequest(http.MethodGet, gatewayServer.URL+"/api/v1/auth/profile", nil)
	profReq.Header.Set("Authorization", "Bearer "+accessToken)
	// Coba spoofing header dari client eksternal (harus ditimpa oleh klaim JWT asli)
	profReq.Header.Set("X-Tenant-ID", "spoofed-tenant-999")

	profRes, err := client.Do(profReq)
	if err != nil {
		t.Fatalf("gateway authenticated profile request failed: %v", err)
	}
	defer profRes.Body.Close()
	if profRes.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on authenticated profile via gateway, got %d", profRes.StatusCode)
	}

	var profEnv commondto.APIResponse[map[string]string]
	if err := json.NewDecoder(profRes.Body).Decode(&profEnv); err != nil {
		t.Fatalf("decode profile response failed: %v", err)
	}

	if profEnv.Data["tenant_id"] != "tnt-e2e-01" || profEnv.Data["role"] != "OWNER" {
		t.Fatalf("unexpected injected identity headers at upstream: %+v", profEnv.Data)
	}
}
