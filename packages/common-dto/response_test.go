package commondto

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewPaginatedResponse(t *testing.T) {
	items := []string{"SKU-001", "SKU-002"}
	resp := NewPaginatedResponse("Products fetched", items, 2, 10, 45, "req-abc")

	if !resp.Success {
		t.Fatal("expected success to be true")
	}
	if resp.Meta == nil {
		t.Fatal("expected meta not to be nil")
	}
	if resp.Meta.TotalPages != 5 {
		t.Errorf("expected 5 total pages for 45 items (10/page), got %d", resp.Meta.TotalPages)
	}
	if resp.RequestID != "req-abc" {
		t.Errorf("expected request_id 'req-abc', got %s", resp.RequestID)
	}
}

func TestWriteJSONErrorResponse(t *testing.T) {
	rec := httptest.NewRecorder()
	errResp := NewErrorResponse(ErrCodeOutOfStock, "Stok produk tidak mencukupi", map[string]any{
		"sku":       "KOPI-ARABICA-250",
		"requested": 5,
		"available": 2,
	}, "req-err-01")

	if err := WriteJSON(rec, http.StatusConflict, errResp); err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	if rec.Code != http.StatusConflict {
		t.Errorf("expected HTTP 409, got %d", rec.Code)
	}

	var decoded APIResponse[any]
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("failed to decode JSON: %v", err)
	}
	if decoded.Success {
		t.Error("expected Success=false")
	}
	if decoded.Error == nil || decoded.Error.Code != ErrCodeOutOfStock {
		t.Errorf("expected error code %s, got %+v", ErrCodeOutOfStock, decoded.Error)
	}
}

func TestEventEnvelopeSerialization(t *testing.T) {
	env := EventEnvelope[OrderCreatedPayload]{
		EventID:       "evt-001",
		EventType:     EventOrderCreated,
		SourceService: "order-service",
		TenantID:      "tnt-100",
		CorrelationID: "corr-999",
		OccurredAt:    time.Now().UTC(),
		Payload: OrderCreatedPayload{
			OrderID:       "ord-2026-0001",
			OutletID:      "out-jkt-01",
			CashierUserID: "usr-cashier-1",
			PaymentMethod: "QRIS",
			TotalAmount:   75000,
			Items: []OrderItemDTO{
				{ProductID: "prd-1", SKU: "ESP-01", Name: "Double Espresso", Quantity: 2, UnitPrice: 37500, Subtotal: 75000},
			},
		},
	}

	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("failed to marshal event envelope: %v", err)
	}

	var roundtrip EventEnvelope[OrderCreatedPayload]
	if err := json.Unmarshal(raw, &roundtrip); err != nil {
		t.Fatalf("failed to unmarshal event envelope: %v", err)
	}

	if roundtrip.Payload.OrderID != "ord-2026-0001" || len(roundtrip.Payload.Items) != 1 {
		t.Errorf("unexpected payload after roundtrip: %+v", roundtrip.Payload)
	}
}
