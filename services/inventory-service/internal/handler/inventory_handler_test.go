package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/handler"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

func TestInventoryHandler_RESTEndpointsAndOpenAPI(t *testing.T) {
	cfg := config.Config{
		ServiceName:              "inventory-handler-test",
		DefaultLowStockThreshold: 5,
	}
	repo := repository.NewMemoryInventoryRepository()
	svc := service.NewInventoryService(cfg, repo)
	h := handler.NewInventoryHandler(svc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	tenantID := "tnt-http-01"

	// 1. OpenAPI YAML endpoint
	docReq := httptest.NewRequest(http.MethodGet, "/api/v1/inventory/openapi.yaml", nil)
	docRec := httptest.NewRecorder()
	mux.ServeHTTP(docRec, docReq)
	if docRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on /openapi.yaml, got %d", docRec.Code)
	}

	// 2. Create Category
	catBody, _ := json.Marshal(map[string]string{
		"name":        "Pastry & Croissant",
		"description": "Aneka kue panggang segar",
	})
	catReq := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/categories", bytes.NewReader(catBody))
	catReq.Header.Set("X-Tenant-ID", tenantID)
	catRec := httptest.NewRecorder()
	mux.ServeHTTP(catRec, catReq)
	if catRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for category, got %d", catRec.Code)
	}

	var catResp commondto.APIResponse[domain.Category]
	_ = json.Unmarshal(catRec.Body.Bytes(), &catResp)

	// 3. Create Product
	prodBody, _ := json.Marshal(map[string]any{
		"category_id":   catResp.Data.ID,
		"sku":           "CROISSANT-BUTTER-01",
		"barcode":       "8990001112223",
		"name":          "Butter Croissant",
		"cost_price":    10000,
		"selling_price": 24000,
	})
	prodReq := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/products", bytes.NewReader(prodBody))
	prodReq.Header.Set("X-Tenant-ID", tenantID)
	prodRec := httptest.NewRecorder()
	mux.ServeHTTP(prodRec, prodReq)
	if prodRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for product, got %d: %s", prodRec.Code, prodRec.Body.String())
	}

	var prodResp commondto.APIResponse[domain.Product]
	_ = json.Unmarshal(prodRec.Body.Bytes(), &prodResp)

	// 4. Stock In (10 pcs di out-01)
	stockInBody, _ := json.Marshal(map[string]any{
		"outlet_id":    "out-01",
		"product_id":   prodResp.Data.ID,
		"quantity":     10,
		"reference_no": "PO-101",
	})
	stockInReq := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/stocks/in", bytes.NewReader(stockInBody))
	stockInReq.Header.Set("X-Tenant-ID", tenantID)
	stockInRec := httptest.NewRecorder()
	mux.ServeHTTP(stockInRec, stockInReq)
	if stockInRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for stock-in, got %d", stockInRec.Code)
	}

	// 5. Reserve Stock (3 pcs untuk ord-501) -> Commit -> Release test
	resBody, _ := json.Marshal(map[string]any{
		"order_id":  "ord-501",
		"outlet_id": "out-01",
		"items": []map[string]any{
			{"product_id": prodResp.Data.ID, "quantity": 3},
		},
	})
	resReq := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/reservations", bytes.NewReader(resBody))
	resReq.Header.Set("X-Tenant-ID", tenantID)
	resRec := httptest.NewRecorder()
	mux.ServeHTTP(resRec, resReq)
	if resRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on reservation, got %d", resRec.Code)
	}

	var resResp commondto.APIResponse[domain.StockReservation]
	_ = json.Unmarshal(resRec.Body.Bytes(), &resResp)

	commitReq := httptest.NewRequest(http.MethodPost, "/api/v1/inventory/reservations/"+resResp.Data.ID+"/commit", nil)
	commitReq.Header.Set("X-Tenant-ID", tenantID)
	commitRec := httptest.NewRecorder()
	mux.ServeHTTP(commitRec, commitReq)
	if commitRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on reservation commit, got %d", commitRec.Code)
	}
}
