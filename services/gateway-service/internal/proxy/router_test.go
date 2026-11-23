package proxy

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/packages/logger"
	"github.com/Ericko9/OmniFlow/services/gateway-service/internal/config"
)

func TestReverseProxyRoutingAndBadGatewayFallback(t *testing.T) {
	// Mock downstream order-service
	mockOrderSvc := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := commondto.NewSuccessResponse("order forwarded", map[string]string{
			"received_path": r.URL.Path,
			"gateway_proxy": r.Header.Get("X-Gateway-Proxy"),
		}, r.Header.Get("X-Request-ID"))
		_ = commondto.WriteJSON(w, http.StatusCreated, resp)
	}))
	defer mockOrderSvc.Close()

	var logBuf bytes.Buffer
	log := logger.New(logger.Config{
		ServiceName: "gateway-test",
		Environment: "test",
		Output:      &logBuf,
	})

	cfg := config.Load()
	cfg.OrderServiceURL = mockOrderSvc.URL
	cfg.InventoryServiceURL = "http://127.0.0.1:59999" // Port tertutup untuk simulasi layanan mati

	rt, err := NewRouter(cfg, log)
	if err != nil {
		t.Fatalf("NewRouter failed: %v", err)
	}

	mux := http.NewServeMux()
	rt.Register(mux)

	// 1. Uji forwarding sukses ke mock order-service
	reqOk := httptest.NewRequest(http.MethodPost, "/api/v1/orders/checkout", nil)
	reqOk.Header.Set("X-Request-ID", "req-proxy-001")
	recOk := httptest.NewRecorder()
	mux.ServeHTTP(recOk, reqOk)

	if recOk.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created from mock order-service, got %d", recOk.Code)
	}

	var okBody commondto.APIResponse[map[string]string]
	if err := json.Unmarshal(recOk.Body.Bytes(), &okBody); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if okBody.Data == nil || (*okBody.Data)["gateway_proxy"] != "OmniFlow-Edge" {
		t.Errorf("expected X-Gateway-Proxy 'OmniFlow-Edge', got %+v", okBody.Data)
	}

	// 2. Uji fallback 502 Bad Gateway ketika inventory-service sedang mati
	reqFail := httptest.NewRequest(http.MethodGet, "/api/v1/inventory/products", nil)
	recFail := httptest.NewRecorder()
	mux.ServeHTTP(recFail, reqFail)

	if recFail.Code != http.StatusBadGateway {
		t.Fatalf("expected 502 Bad Gateway when downstream is unreachable, got %d", recFail.Code)
	}
}
