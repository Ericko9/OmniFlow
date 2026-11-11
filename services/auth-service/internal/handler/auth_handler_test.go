package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/handler"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/service"
)

func setupTestMux() *http.ServeMux {
	cfg := config.Config{
		ServiceName:      "auth-service-test",
		JWTAccessSecret:  "unit_test_access_secret_key_32_bytes_min",
		JWTRefreshSecret: "unit_test_refresh_secret_key_32_bytes_min",
		AccessTokenTTL:   15 * time.Minute,
		RefreshTokenTTL:  24 * time.Hour,
	}
	repo := repository.NewMemoryAuthRepository()
	sessions := repository.NewMemorySessionStore()
	svc := service.NewAuthService(cfg, repo, sessions)
	h := handler.NewAuthHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return mux
}

func TestAuthHandler_RegisterAndDuplicateValidation(t *testing.T) {
	mux := setupTestMux()

	payload := map[string]string{
		"tenant_name":     "Toko Roti Bahagia",
		"business_type":   "BAKERY",
		"outlet_name":     "Cabang Bandung",
		"owner_full_name": "Siti Aminah",
		"owner_email":     "siti@rotibahagia.id",
		"owner_password":  "RotiEnak123!",
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec.Code, rec.Body.String())
	}

	// Percobaan daftar ulang dengan email yang sama harus menghasilkan 409 Conflict
	reqDup := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	reqDup.Header.Set("Content-Type", "application/json")
	recDup := httptest.NewRecorder()
	mux.ServeHTTP(recDup, reqDup)

	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on duplicate email, got %d", recDup.Code)
	}
}

func TestAuthHandler_LoginAndRBACStaffManagement(t *testing.T) {
	mux := setupTestMux()

	// 1. Register Tenant & Owner
	regBody, _ := json.Marshal(map[string]string{
		"tenant_name":     "Martabak Sultan POS",
		"owner_full_name": "Rizky Pratama",
		"owner_email":     "rizky@martabaksultan.id",
		"owner_password":  "SultanPass99!",
	})
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	regRec := httptest.NewRecorder()
	mux.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register failed: %d", regRec.Code)
	}

	// 2. Login Owner
	loginBody, _ := json.Marshal(map[string]string{
		"email":    "rizky@martabaksultan.id",
		"password": "SultanPass99!",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginRec := httptest.NewRecorder()
	mux.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login failed: %d", loginRec.Code)
	}

	var loginResp commondto.APIResponse[service.LoginOutput]
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("unmarshal login response failed: %v", err)
	}
	ownerToken := loginResp.Data.Tokens.AccessToken

	// 3. Owner membuat akun Cashier baru (`users:write` diizinkan untuk OWNER)
	staffBody, _ := json.Marshal(map[string]string{
		"full_name": "Dina Kasir",
		"email":     "dina@martabaksultan.id",
		"password":  "KasirAman123!",
		"role":      "CASHIER",
	})
	staffReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/users", bytes.NewReader(staffBody))
	staffReq.Header.Set("Authorization", "Bearer "+ownerToken)
	staffRec := httptest.NewRecorder()
	mux.ServeHTTP(staffRec, staffReq)
	if staffRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for owner creating staff, got %d: %s", staffRec.Code, staffRec.Body.String())
	}

	// 4. Login sebagai Cashier dan coba akses endpoint `POST /api/v1/auth/users` -> harus ditolak 403 Forbidden
	cashierLoginBody, _ := json.Marshal(map[string]string{
		"email":    "dina@martabaksultan.id",
		"password": "KasirAman123!",
	})
	cashierLoginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(cashierLoginBody))
	cashierLoginRec := httptest.NewRecorder()
	mux.ServeHTTP(cashierLoginRec, cashierLoginReq)

	var cashierLoginResp commondto.APIResponse[service.LoginOutput]
	_ = json.Unmarshal(cashierLoginRec.Body.Bytes(), &cashierLoginResp)
	cashierToken := cashierLoginResp.Data.Tokens.AccessToken

	forbiddenReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/users", bytes.NewReader(staffBody))
	forbiddenReq.Header.Set("Authorization", "Bearer "+cashierToken)
	forbiddenRec := httptest.NewRecorder()
	mux.ServeHTTP(forbiddenRec, forbiddenReq)

	if forbiddenRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when CASHIER tries to create staff, got %d", forbiddenRec.Code)
	}
}
