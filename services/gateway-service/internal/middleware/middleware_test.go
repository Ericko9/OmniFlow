package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/packages/logger"
)

func TestTokenBucketLimiter(t *testing.T) {
	limiter := NewTokenBucketLimiter(10, 3)

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// 3 request pertama harus diizinkan (sesuai kapasitas burst=3)
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/inventory/products", nil)
		req.RemoteAddr = "192.168.1.50:54321"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200 OK, got %d", i+1, rec.Code)
		}
	}

	// Request ke-4 dari IP yang sama harus ditolak dengan 429 Too Many Requests
	req := httptest.NewRequest(http.MethodGet, "/api/v1/inventory/products", nil)
	req.RemoteAddr = "192.168.1.50:54321"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "1" {
		t.Errorf("expected Retry-After header '1', got '%s'", rec.Header().Get("Retry-After"))
	}
}

func TestJWTPreAuthAndAntiSpoofing(t *testing.T) {
	secret := "super-secret-omniflow-test-key-32bytes"
	now := time.Now().UTC()

	validClaims := JWTClaims{
		Sub:      "usr-cashier-007",
		TenantID: "tnt-kopi-nusantara",
		OutletID: "out-bandung-01",
		Role:     "CASHIER",
		Iat:      now.Unix(),
		Exp:      now.Add(15 * time.Minute).Unix(),
	}
	token, err := SignHS256Token(validClaims, secret)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	var capturedTenant, capturedUser, capturedOutlet, capturedRole string
	protected := JWTPreAuth(secret, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedUser = r.Header.Get("X-User-ID")
		capturedTenant = r.Header.Get("X-Tenant-ID")
		capturedOutlet = r.Header.Get("X-Outlet-ID")
		capturedRole = r.Header.Get("X-User-Role")
		w.WriteHeader(http.StatusOK)
	}))

	// 1. Valid Bearer Token -> Injeksi header identitas & timpa header palsu (spoofed)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Tenant-ID", "spoofed-hacker-tenant")
	rec := httptest.NewRecorder()

	protected.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for valid token, got %d", rec.Code)
	}
	if capturedTenant != "tnt-kopi-nusantara" {
		t.Errorf("expected verified tenant 'tnt-kopi-nusantara', got '%s'", capturedTenant)
	}
	if capturedUser != "usr-cashier-007" || capturedOutlet != "out-bandung-01" || capturedRole != "CASHIER" {
		t.Errorf("unexpected injected claims: user=%s outlet=%s role=%s", capturedUser, capturedOutlet, capturedRole)
	}

	// 2. Public route (/api/v1/auth/login) harus lolos tanpa token namun tetap membersihkan header spoofed
	reqPub := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	reqPub.Header.Set("X-Tenant-ID", "spoofed-tenant")
	recPub := httptest.NewRecorder()
	protected.ServeHTTP(recPub, reqPub)

	if recPub.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on public route, got %d", recPub.Code)
	}
	if capturedTenant != "" {
		t.Errorf("expected spoofed X-Tenant-ID to be stripped on public route, got '%s'", capturedTenant)
	}

	// 3. Expired Token -> 401 Unauthorized
	expiredToken, _ := SignHS256Token(JWTClaims{
		Sub:      "usr-1",
		TenantID: "tnt-1",
		Exp:      now.Add(-5 * time.Minute).Unix(),
	}, secret)

	reqExp := httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil)
	reqExp.Header.Set("Authorization", "Bearer "+expiredToken)
	recExp := httptest.NewRecorder()
	protected.ServeHTTP(recExp, reqExp)

	if recExp.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized for expired token, got %d", recExp.Code)
	}
}

func TestCORSAndPanicRecovery(t *testing.T) {
	var buf bytes.Buffer
	log := logger.New(logger.Config{
		ServiceName: "gateway-test",
		Environment: "test",
		Output:      &buf,
	})

	chain := RequestIDAndRecovery(log)(
		CORS([]string{"http://localhost:3000"})(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/panic" {
					panic("simulated unexpected crash")
				}
				w.WriteHeader(http.StatusOK)
			}),
		),
	)

	// 1. Preflight OPTIONS
	reqOpt := httptest.NewRequest(http.MethodOptions, "/api/v1/orders", nil)
	reqOpt.Header.Set("Origin", "http://localhost:3000")
	recOpt := httptest.NewRecorder()
	chain.ServeHTTP(recOpt, reqOpt)

	if recOpt.Code != http.StatusNoContent {
		t.Fatalf("expected 204 No Content for OPTIONS, got %d", recOpt.Code)
	}
	if recOpt.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Errorf("expected CORS Allow-Origin header, got '%s'", recOpt.Header().Get("Access-Control-Allow-Origin"))
	}

	// 2. Panic Recovery & Auto Request-ID
	reqPanic := httptest.NewRequest(http.MethodGet, "/panic", nil)
	recPanic := httptest.NewRecorder()
	chain.ServeHTTP(recPanic, reqPanic)

	if recPanic.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 Internal Server Error on panic, got %d", recPanic.Code)
	}
	if recPanic.Header().Get("X-Request-ID") == "" {
		t.Error("expected auto-generated X-Request-ID header")
	}

	var errEnv commondto.APIResponse[any]
	if err := json.Unmarshal(recPanic.Body.Bytes(), &errEnv); err != nil {
		t.Fatalf("failed to parse panic error JSON: %v", err)
	}
	if errEnv.Success {
		t.Error("expected success=false on panic response")
	}
}

func BenchmarkTokenBucketLimiter(b *testing.B) {
	limiter := NewTokenBucketLimiter(100000, 100000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		limiter.Allow("10.0.0.1")
	}
}

func BenchmarkVerifyHS256Token(b *testing.B) {
	secret := "benchmark-secret-key-omniflow-32b"
	now := time.Now().UTC()
	tok, _ := SignHS256Token(JWTClaims{
		Sub:      "usr-bench",
		TenantID: "tnt-bench",
		Role:     "ADMIN",
		Exp:      now.Add(time.Hour).Unix(),
	}, secret)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = VerifyHS256Token(tok, secret, now)
	}
}
