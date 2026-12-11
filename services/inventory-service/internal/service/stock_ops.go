package service

import (
	"context"
	"strings"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
)

// StockInInput merepresentasikan penerimaan stok masuk baru (Purchase Order / Restock Gudang).
type StockInInput struct {
	OutletID          string `json:"outlet_id"`
	ProductID         string `json:"product_id"`
	Quantity          int    `json:"quantity"`
	ReferenceNo       string `json:"reference_no"`
	Notes             string `json:"notes"`
	LowStockThreshold *int   `json:"low_stock_threshold,omitempty"`
}

// StockAdjustmentInput merepresentasikan penyesuaian stok (Stock Opname / Barang Rusak / Selisih).
type StockAdjustmentInput struct {
	OutletID          string `json:"outlet_id"`
	ProductID         string `json:"product_id"`
	QuantityDelta     int    `json:"quantity_delta"`
	ReferenceNo       string `json:"reference_no"`
	ReasonNotes       string `json:"reason_notes"`
	LowStockThreshold *int   `json:"low_stock_threshold,omitempty"`
}

// StockMutationOutput menggabungkan posisi stok terbaru dan catatan buku besar mutasi (ledger).
type StockMutationOutput struct {
	Stock    domain.OutletStock   `json:"stock"`
	Movement domain.StockMovement `json:"movement"`
}

// RecordStockIn menambahkan stok masuk baru (Purchase Order / Supplier Delivery) ke cabang tertentu.
func (s *InventoryService) RecordStockIn(ctx context.Context, tenantID, userID string, in StockInInput) (*StockMutationOutput, error) {
	outletID := strings.TrimSpace(in.OutletID)
	productID := strings.TrimSpace(in.ProductID)
	if tenantID == "" || outletID == "" || productID == "" || in.Quantity <= 0 {
		return nil, ErrInvalidInput
	}

	refNo := strings.TrimSpace(in.ReferenceNo)
	if refNo == "" {
		refNo = newID("PO")
	}

	st, mov, err := s.repo.MutateOutletStock(
		ctx,
		tenantID,
		outletID,
		productID,
		in.Quantity,
		newID("mov"),
		domain.MovementStockIn,
		refNo,
		strings.TrimSpace(in.Notes),
		userID,
		in.LowStockThreshold,
		s.cfg.DefaultLowStockThreshold,
	)
	if err != nil {
		return nil, err
	}

	return &StockMutationOutput{
		Stock:    *st,
		Movement: *mov,
	}, nil
}

// RecordStockAdjustment mencatat penyesuaian stok (Stock Opname positif maupun negatif).
func (s *InventoryService) RecordStockAdjustment(ctx context.Context, tenantID, userID string, in StockAdjustmentInput) (*StockMutationOutput, error) {
	outletID := strings.TrimSpace(in.OutletID)
	productID := strings.TrimSpace(in.ProductID)
	reason := strings.TrimSpace(in.ReasonNotes)
	if tenantID == "" || outletID == "" || productID == "" || in.QuantityDelta == 0 || reason == "" {
		return nil, ErrInvalidInput
	}

	refNo := strings.TrimSpace(in.ReferenceNo)
	if refNo == "" {
		refNo = newID("ADJ")
	}

	st, mov, err := s.repo.MutateOutletStock(
		ctx,
		tenantID,
		outletID,
		productID,
		in.QuantityDelta,
		newID("mov"),
		domain.MovementAdjustment,
		refNo,
		reason,
		userID,
		in.LowStockThreshold,
		s.cfg.DefaultLowStockThreshold,
	)
	if err != nil {
		return nil, err
	}

	return &StockMutationOutput{
		Stock:    *st,
		Movement: *mov,
	}, nil
}

// ListOutletStocks mengembalikan posisi stok pada satu cabang (atau seluruh cabang jika outletID kosong).
func (s *InventoryService) ListOutletStocks(ctx context.Context, tenantID, outletID string) ([]domain.OutletStock, error) {
	return s.repo.ListOutletStocks(ctx, tenantID, strings.TrimSpace(outletID))
}

// ListStockMovements mengembalikan riwayat buku besar mutasi stok.
func (s *InventoryService) ListStockMovements(ctx context.Context, tenantID, outletID string) ([]domain.StockMovement, error) {
	return s.repo.ListStockMovements(ctx, tenantID, strings.TrimSpace(outletID))
}
