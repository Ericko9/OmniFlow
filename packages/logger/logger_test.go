package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggerWithContextJSON(t *testing.T) {
	var buf bytes.Buffer
	log := New(Config{
		ServiceName: "auth-service",
		Environment: "test",
		Level:       "debug",
		Format:      "json",
		Output:      &buf,
	})

	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-12345")
	ctx = WithTenantID(ctx, "tenant-abc")
	ctx = WithUserID(ctx, "usr-999")

	log.WithContext(ctx).Info("user authenticated", "role", "cashier")

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to unmarshal log json: %v", err)
	}

	if entry["service"] != "auth-service" {
		t.Errorf("expected service 'auth-service', got %v", entry["service"])
	}
	if entry["request_id"] != "req-12345" {
		t.Errorf("expected request_id 'req-12345', got %v", entry["request_id"])
	}
	if entry["tenant_id"] != "tenant-abc" {
		t.Errorf("expected tenant_id 'tenant-abc', got %v", entry["tenant_id"])
	}
	if entry["user_id"] != "usr-999" {
		t.Errorf("expected user_id 'usr-999', got %v", entry["user_id"])
	}
	if entry["role"] != "cashier" {
		t.Errorf("expected role 'cashier', got %v", entry["role"])
	}
}

func TestHTTPMiddleware(t *testing.T) {
	var buf bytes.Buffer
	log := New(Config{
		ServiceName: "gateway-service",
		Environment: "test",
		Level:       "info",
		Format:      "json",
		Output:      &buf,
	})

	handler := log.HTTPMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	req.Header.Set("X-Request-ID", "trace-xyz-001")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}
	if rec.Header().Get("X-Request-ID") != "trace-xyz-001" {
		t.Errorf("expected X-Request-ID header to be echoed")
	}

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("failed to parse middleware log: %v", err)
	}
	if entry["path"] != "/api/v1/orders" {
		t.Errorf("expected path '/api/v1/orders', got %v", entry["path"])
	}
}
