package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/events"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/handler"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/service"
)

func TestAuthHTTPServer_FullLifecycleAndTokenRotation(t *testing.T) {
	cfg := config.Config{
		ServiceName:      "auth-service-integration",
		Environment:      "test",
		JWTAccessSecret:  "integration_access_secret_key_32_bytes_minimum",
		JWTRefreshSecret: "integration_refresh_secret_key_32_bytes_minimum",
		AccessTokenTTL:   15 * time.Minute,
		RefreshTokenTTL:  48 * time.Hour,
	}

	repo := repository.NewMemoryAuthRepository()
	sessions := repository.NewMemorySessionStore()
	publisher := events.NewBrokerEventPublisher("amqp://localhost:5672/%2fomniflow")
	svc := service.NewAuthService(cfg, repo, sessions).WithEventPublisher(publisher)
	h := handler.NewAuthHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := ts.Client()

	// Step 1: Register Tenant & Owner
	regPayload, _ := json.Marshal(map[string]string{
		"tenant_name":     "Gelato Nusantara Group",
		"tenant_slug":     "gelato-nusantara",
		"business_type":   "FNB",
		"outlet_name":     "Gelato Nusantara - Kemang",
		"owner_full_name": "Nadia Kusuma",
		"owner_email":     "nadia@gelatonusantara.id",
		"owner_password":  "GelatoDingin123!",
	})
	resp, err := client.Post(ts.URL+"/api/v1/auth/register", "application/json", bytes.NewReader(regPayload))
	if err != nil {
		t.Fatalf("POST /register failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", resp.StatusCode)
	}

	// Verify RabbitMQ outbox published both tenant.created and user.registered
	if len(publisher.PublishedMessages()) != 2 {
		t.Fatalf("expected 2 domain events after registration, got %d", len(publisher.PublishedMessages()))
	}

	// Step 2: Login Owner
	loginPayload, _ := json.Marshal(map[string]string{
		"email":    "nadia@gelatonusantara.id",
		"password": "GelatoDingin123!",
	})
	loginResp, err := client.Post(ts.URL+"/api/v1/auth/login", "application/json", bytes.NewReader(loginPayload))
	if err != nil {
		t.Fatalf("POST /login failed: %v", err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on login, got %d", loginResp.StatusCode)
	}

	var loginData commondto.APIResponse[service.LoginOutput]
	if err := json.NewDecoder(loginResp.Body).Decode(&loginData); err != nil {
		t.Fatalf("decode login response failed: %v", err)
	}
	tokenPair1 := loginData.Data.Tokens

	// Step 3: Rotate Refresh Token (One-Time Use)
	refreshPayload1, _ := json.Marshal(map[string]string{
		"refresh_token": tokenPair1.RefreshToken,
	})
	refreshResp, err := client.Post(ts.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(refreshPayload1))
	if err != nil {
		t.Fatalf("POST /refresh failed: %v", err)
	}
	defer refreshResp.Body.Close()
	if refreshResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on refresh rotation, got %d", refreshResp.StatusCode)
	}

	var rotatedData commondto.APIResponse[domain.TokenPair]
	if err := json.NewDecoder(refreshResp.Body).Decode(&rotatedData); err != nil {
		t.Fatalf("decode rotated token failed: %v", err)
	}
	tokenPair2 := rotatedData.Data

	// Step 4: Replay Attack Check (Old Refresh Token Must Be Rejected)
	replayResp, err := client.Post(ts.URL+"/api/v1/auth/refresh", "application/json", bytes.NewReader(refreshPayload1))
	if err != nil {
		t.Fatalf("POST /refresh replay check failed: %v", err)
	}
	defer replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized on replayed refresh token, got %d", replayResp.StatusCode)
	}

	// Step 5: Access Profile with Rotated Access Token
	profReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/auth/profile", nil)
	profReq.Header.Set("Authorization", "Bearer "+tokenPair2.AccessToken)
	profResp, err := client.Do(profReq)
	if err != nil {
		t.Fatalf("GET /profile failed: %v", err)
	}
	defer profResp.Body.Close()
	if profResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on profile with rotated token, got %d", profResp.StatusCode)
	}

	// Step 6: Logout and Verify Immediate Access Token Blacklist
	logoutPayload, _ := json.Marshal(map[string]string{
		"refresh_token": tokenPair2.RefreshToken,
	})
	logoutReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/auth/logout", bytes.NewReader(logoutPayload))
	logoutReq.Header.Set("Authorization", "Bearer "+tokenPair2.AccessToken)
	logoutReq.Header.Set("Content-Type", "application/json")
	logoutResp, err := client.Do(logoutReq)
	if err != nil {
		t.Fatalf("POST /logout failed: %v", err)
	}
	defer logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK on logout, got %d", logoutResp.StatusCode)
	}

	profAfterLogoutReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/auth/profile", nil)
	profAfterLogoutReq.Header.Set("Authorization", "Bearer "+tokenPair2.AccessToken)
	profAfterLogoutResp, err := client.Do(profAfterLogoutReq)
	if err != nil {
		t.Fatalf("GET /profile after logout failed: %v", err)
	}
	defer profAfterLogoutResp.Body.Close()
	if profAfterLogoutResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized for blacklisted access token, got %d", profAfterLogoutResp.StatusCode)
	}
}
