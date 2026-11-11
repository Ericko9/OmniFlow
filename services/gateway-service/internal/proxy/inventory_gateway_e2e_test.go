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

func TestGatewayToInventoryService_EndToEndRoutingAndTenantHeaderInjection(t *testing.T) {
	sharedSecret := "inventory_gateway_e2e_secret_key_32_bytes_min"

	invMux := http.NewServeMux()
	invMux.HandleFunc("GET /api/v1/inventory/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("openapi: 3.0.3\n"))
	})

	invMux.HandleFunc("POST /api/v1/inventory/products", func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("product created via gateway", map[string]string{
			"tenant_id": r.Header.Get("X-Tenant-ID"),
			"user_id":   r.Header.Get("X-User-ID"),
			"role":      r.Header.Get("X-User-Role"),
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusCreated, resp)
	})

	upstreamInv := httptest.NewServer(invMux)
	defer upstreamInv.Close()

	log := logger.New(logger.Config{
		ServiceName: "gateway-inv-e2e",
		Environment: "test",
		Level:       "error",
		Format:      "json",
	})

	gwCfg := config.Config{
		ServiceName:         "gateway-service",
		JWTSecret:           sharedSecret,
		AuthServiceURL:      "http://127.0.0.1:18081",
		InventoryServiceURL: upstreamInv.URL,
		OrderServiceURL:     "http://127.0.0.1:18083",
		PaymentServiceURL:   "http://127.0.0.1:18084",
		AnalyticsServiceURL: "http://127.0.0.1:18085",
	}

	rt, err := proxy.NewRouter(gwCfg, log)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	gwMux := http.NewServeMux()
	rt.Register(gwMux)

	gwHandler := middleware.JWTPreAuth(gwCfg.JWTSecret, nil)(gwMux)
	gatewayServer := httptest.NewServer(gwHandler)
	defer gatewayServer.Close()

	client := gatewayServer.Client()

	// 1. Public OpenAPI Spec harus dapat diakses tanpa token
	docRes, err := client.Get(gatewayServer.URL + "/api/v1/inventory/openapi.yaml")
	if err != nil {
		t.Fatalf("GET /openapi.yaml failed: %v", err)
	}
	defer docRes.Body.Close()
	if docRes.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on public inventory openapi spec, got %d", docRes.StatusCode)
	}

	// 2. Protected Endpoint: POST /api/v1/inventory/products meneruskan X-Tenant-ID dari JWT
	now := time.Now().UTC()
	token, _ := middleware.SignHS256Token(middleware.JWTClaims{
		JTI:      "jti-inv-01",
		Sub:      "usr-warehouse-99",
		TenantID: "tnt-retail-99",
		OutletID: "out-main-99",
		Role:     "WAREHOUSE",
		Iat:      now.Unix(),
		Exp:      now.Add(15 * time.Minute).Unix(),
	}, sharedSecret)

	req, _ := http.NewRequest(http.MethodPost, gatewayServer.URL+"/api/v1/inventory/products", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("POST /products via gateway failed: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", res.StatusCode)
	}

	var body commondto.APIResponse[map[string]string]
	_ = json.NewDecoder(res.Body).Decode(&body)
	if body.Data["tenant_id"] != "tnt-retail-99" || body.Data["role"] != "WAREHOUSE" {
		t.Fatalf("unexpected upstream headers received by inventory-service: %+v", body.Data)
	}
}
