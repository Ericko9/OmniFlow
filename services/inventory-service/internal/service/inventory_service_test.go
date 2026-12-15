package service_test

import (
	"context"
	"testing"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/config"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

func TestInventoryService_CatalogStockInTransferAndLowStockAlerts(t *testing.T) {
	cfg := config.Config{
		ServiceName:              "inventory-service-test",
		DefaultLowStockThreshold: 10,
	}
	repo := repository.NewMemoryInventoryRepository()
	svc := service.NewInventoryService(cfg, repo)
	ctx := context.Background()
	tenantID := "tnt-coffee-01"

	// 1. Create Category
	cat, err := svc.CreateCategory(ctx, tenantID, service.CreateCategoryInput{
		Name:        "Biji Kopi Nusantara",
		Description: "Kategori biji kopi sangrai arabika & robusta",
	})
	if err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	// 2. Create Master Product with SKU & Barcode
	prod, err := svc.CreateProduct(ctx, tenantID, service.CreateProductInput{
		CategoryID:   cat.ID,
		UnitCode:     "BAG",
		SKU:          "BEAN-GAYO-250",
		Barcode:      "8991234567890",
		Name:         "Arabika Aceh Gayo 250g",
		CostPrice:    65000,
		SellingPrice: 95000,
	})
	if err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}

	// 3. Barcode Lookup
	found, err := svc.LookupProductByCode(ctx, tenantID, "8991234567890")
	if err != nil || found.ID != prod.ID {
		t.Fatalf("LookupProductByCode failed: %v", err)
	}

	// 4. Stock In (Gudang Pusat "out-hq" menerima 50 bag dengan threshold 15)
	threshold := 15
	stockInRes, err := svc.RecordStockIn(ctx, tenantID, "usr-warehouse-01", service.StockInInput{
		OutletID:          "out-hq",
		ProductID:         prod.ID,
		Quantity:          50,
		ReferenceNo:       "PO-2026-0001",
		Notes:             "Restock awal dari supplier Gayo",
		LowStockThreshold: &threshold,
	})
	if err != nil {
		t.Fatalf("RecordStockIn failed: %v", err)
	}
	if stockInRes.Stock.QuantityAvailable != 50 {
		t.Fatalf("expected 50 available stock at out-hq, got %d", stockInRes.Stock.QuantityAvailable)
	}

	// 5. Stock Transfer Antar Cabang ("out-hq" -> "out-senopati" sebanyak 38 bag)
	tr, err := svc.CreateStockTransfer(ctx, tenantID, "usr-warehouse-01", service.CreateTransferInput{
		SourceOutletID:      "out-hq",
		DestinationOutletID: "out-senopati",
		Items: []domain.StockTransferItem{
			{ProductID: prod.ID, Quantity: 38},
		},
		Notes: "Pengiriman stok mingguan ke cabang Senopati",
	})
	if err != nil {
		t.Fatalf("CreateStockTransfer failed: %v", err)
	}
	if tr.Status != domain.TransferStatusDraft {
		t.Fatalf("expected DRAFT status, got %s", tr.Status)
	}

	// Dispatch (DRAFT -> IN_TRANSIT, stok out-hq berkurang 50 - 38 = 12)
	dispatched, err := svc.DispatchStockTransfer(ctx, tenantID, "usr-warehouse-01", tr.ID)
	if err != nil || dispatched.Status != domain.TransferStatusInTransit {
		t.Fatalf("DispatchStockTransfer failed: %v", err)
	}

	// Receive (IN_TRANSIT -> RECEIVED, stok out-senopati bertambah 38)
	received, err := svc.ReceiveStockTransfer(ctx, tenantID, "usr-manager-senopati", tr.ID)
	if err != nil || received.Status != domain.TransferStatusReceived {
		t.Fatalf("ReceiveStockTransfer failed: %v", err)
	}

	// 6. Cek Low-Stock Alert di Gudang Pusat ("out-hq" kini sisa 12, sedangkan threshold = 15)
	alerts, err := svc.ListLowStockAlerts(ctx, tenantID, "out-hq")
	if err != nil {
		t.Fatalf("ListLowStockAlerts failed: %v", err)
	}
	if len(alerts) != 1 || alerts[0].Severity != "LOW_STOCK" || alerts[0].QuantityAvailable != 12 {
		t.Fatalf("expected 1 LOW_STOCK alert with 12 available units at out-hq, got %+v", alerts)
	}
}
