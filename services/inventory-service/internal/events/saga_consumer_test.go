package events_test

import (
	"context"
	"testing"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/events"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

func TestSagaEventCoordinator_ReserveAutoReleaseAndCommit(t *testing.T) {
	cfg := config.Config{
		ServiceName:              "inventory-saga-test",
		DefaultLowStockThreshold: 5,
	}
	repo := repository.NewMemoryInventoryRepository()
	svc := service.NewInventoryService(cfg, repo)
	coord := events.NewSagaEventCoordinator(svc)
	ctx := context.Background()

	tenantID := "tnt-saga-01"
	outletID := "out-saga-01"

	cat, _ := svc.CreateCategory(ctx, tenantID, service.CreateCategoryInput{Name: "Minuman Dingin"})
	prod, _ := svc.CreateProduct(ctx, tenantID, service.CreateProductInput{
		CategoryID:   cat.ID,
		SKU:          "MATCHA-LATTE-01",
		Name:         "Iced Matcha Latte",
		CostPrice:    12000,
		SellingPrice: 28000,
	})
	_, _ = svc.RecordStockIn(ctx, tenantID, "usr-01", service.StockInInput{
		OutletID:  outletID,
		ProductID: prod.ID,
		Quantity:  5,
	})

	// 1. Order #1 dibuat sebanyak 2 cup -> stok dikunci sementara (Available: 5 -> 3)
	err := coord.HandleOrderCreated(ctx, commondto.EventEnvelope[commondto.OrderCreatedPayload]{
		EventID:   "evt-ord-1",
		EventType: commondto.EventOrderCreated,
		TenantID:  tenantID,
		Payload: commondto.OrderCreatedPayload{
			OrderID:  "ord-001",
			OutletID: outletID,
			Items: []commondto.OrderItemDTO{
				{ProductID: prod.ID, SKU: prod.SKU, Quantity: 2},
			},
		},
	})
	if err != nil {
		t.Fatalf("HandleOrderCreated failed: %v", err)
	}

	emitted := coord.PublishedEvents()
	if len(emitted) != 1 || emitted[0].RoutingKey != commondto.EventStockReserved {
		t.Fatalf("expected inventory.stock_reserved event, got %+v", emitted)
	}

	// 2. Order #1 dibatalkan (`order.cancelled`) -> stok otomatis dilepaskan kembali (Available: 3 -> 5)
	err = coord.HandleOrderCancelled(ctx, commondto.EventEnvelope[commondto.OrderCancelledPayload]{
		EventID:   "evt-cancel-1",
		EventType: commondto.EventOrderCancelled,
		TenantID:  tenantID,
		Payload: commondto.OrderCancelledPayload{
			OrderID:     "ord-001",
			OutletID:    outletID,
			Reason:      "Pelanggan membatalkan pembayaran QRIS",
			CancelledAt: time.Now().UTC(),
		},
	})
	if err != nil {
		t.Fatalf("HandleOrderCancelled failed: %v", err)
	}

	stocks, _ := svc.ListOutletStocks(ctx, tenantID, outletID)
	if stocks[0].QuantityAvailable != 5 || stocks[0].QuantityReserved != 0 {
		t.Fatalf("expected stock restored to 5 available after order.cancelled, got %+v", stocks[0])
	}

	// 3. Order #2 dibuat sebanyak 2 cup lalu berhasil dibayar (`payment.succeeded`) -> OnHand: 5 -> 3
	_ = coord.HandleOrderCreated(ctx, commondto.EventEnvelope[commondto.OrderCreatedPayload]{
		EventID:   "evt-ord-2",
		EventType: commondto.EventOrderCreated,
		TenantID:  tenantID,
		Payload: commondto.OrderCreatedPayload{
			OrderID:  "ord-002",
			OutletID: outletID,
			Items: []commondto.OrderItemDTO{
				{ProductID: prod.ID, SKU: prod.SKU, Quantity: 2},
			},
		},
	})

	if err := coord.HandlePaymentSucceeded(ctx, commondto.EventEnvelope[commondto.PaymentCompletedPayload]{
		EventID:   "evt-pay-2",
		EventType: commondto.EventPaymentSucceeded,
		TenantID:  tenantID,
		Payload: commondto.PaymentCompletedPayload{
			OrderID:   "ord-002",
			PaymentID: "pay-002",
		},
	}); err != nil {
		t.Fatalf("HandlePaymentSucceeded failed: %v", err)
	}

	stocksAfterCommit, _ := svc.ListOutletStocks(ctx, tenantID, outletID)
	if stocksAfterCommit[0].QuantityOnHand != 3 || stocksAfterCommit[0].QuantityReserved != 0 {
		t.Fatalf("expected QuantityOnHand=3 and QuantityReserved=0 after payment.succeeded, got %+v", stocksAfterCommit[0])
	}
}
