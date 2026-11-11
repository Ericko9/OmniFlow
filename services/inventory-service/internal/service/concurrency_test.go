package service_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

func TestInventoryService_100ConcurrentRequestsOn1RemainingStock(t *testing.T) {
	cfg := config.Config{
		ServiceName:              "inventory-concurrency-test",
		DefaultLowStockThreshold: 5,
	}
	repo := repository.NewMemoryInventoryRepository()
	svc := service.NewInventoryService(cfg, repo)
	ctx := context.Background()

	tenantID := "tnt-flashsale-01"
	outletID := "out-flagship-01"

	cat, err := svc.CreateCategory(ctx, tenantID, service.CreateCategoryInput{
		Name: "Limited Edition Tumbler",
	})
	if err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	prod, err := svc.CreateProduct(ctx, tenantID, service.CreateProductInput{
		CategoryID:   cat.ID,
		SKU:          "TUMBLER-GOLD-01",
		Name:         "OmniFlow Gold Edition Tumbler",
		CostPrice:    150000,
		SellingPrice: 299000,
	})
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}

	// Hanya tersedia tepat 1 unit stok di cabang Flagship!
	if _, err := svc.RecordStockIn(ctx, tenantID, "usr-admin", service.StockInInput{
		OutletID:    outletID,
		ProductID:   prod.ID,
		Quantity:    1,
		ReferenceNo: "PO-LIMITED-001",
	}); err != nil {
		t.Fatalf("RecordStockIn failed: %v", err)
	}

	const workers = 100
	var (
		wg                sync.WaitGroup
		startGate         = make(chan struct{})
		successCount      atomic.Int32
		insufficientCount atomic.Int32
		otherErrCount     atomic.Int32
	)

	wg.Add(workers)
	for i := 0; i < workers; i++ {
		workerID := i
		go func() {
			defer wg.Done()
			<-startGate

			_, err := svc.ReserveStockForOrder(ctx, tenantID, service.ReserveStockInput{
				OrderID:  fmt.Sprintf("ord-concurrent-%03d", workerID),
				OutletID: outletID,
				Items: []domain.StockReservationItem{
					{ProductID: prod.ID, Quantity: 1},
				},
			})
			if err == nil {
				successCount.Add(1)
				return
			}
			if errors.Is(err, repository.ErrInsufficientStock) {
				insufficientCount.Add(1)
				return
			}
			otherErrCount.Add(1)
		}()
	}

	// Lepaskan 100 goroutine secara serentak pada milidetik yang sama
	close(startGate)
	wg.Wait()

	if successCount.Load() != 1 {
		t.Fatalf("expected exactly 1 successful reservation, got %d (insufficient=%d, otherErr=%d)",
			successCount.Load(), insufficientCount.Load(), otherErrCount.Load())
	}
	if insufficientCount.Load() != 99 {
		t.Fatalf("expected 99 ErrInsufficientStock rejections, got %d", insufficientCount.Load())
	}

	stocks, err := svc.ListOutletStocks(ctx, tenantID, outletID)
	if err != nil || len(stocks) != 1 {
		t.Fatalf("ListOutletStocks failed: %v", err)
	}
	if stocks[0].QuantityOnHand != 1 || stocks[0].QuantityReserved != 1 || stocks[0].QuantityAvailable != 0 {
		t.Fatalf("unexpected final stock state after 100 concurrent requests: %+v", stocks[0])
	}
}
