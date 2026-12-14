package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/repository"
)

var (
	ErrSameOutletTransfer = errors.New("source_outlet_id and destination_outlet_id must be different")
	ErrInvalidTransferSt  = errors.New("invalid stock transfer state transition")
)

// CreateTransferInput merepresentasikan request pembuatan dokumen pengiriman stok antar cabang (Draft).
type CreateTransferInput struct {
	SourceOutletID      string                     `json:"source_outlet_id"`
	DestinationOutletID string                     `json:"destination_outlet_id"`
	Items               []domain.StockTransferItem `json:"items"`
	Notes               string                     `json:"notes"`
}

// CreateStockTransfer membuat dokumen transfer stok baru berstatus `DRAFT`.
func (s *InventoryService) CreateStockTransfer(ctx context.Context, tenantID, userID string, in CreateTransferInput) (*domain.StockTransfer, error) {
	src := strings.TrimSpace(in.SourceOutletID)
	dst := strings.TrimSpace(in.DestinationOutletID)
	if tenantID == "" || src == "" || dst == "" || len(in.Items) == 0 {
		return nil, ErrInvalidInput
	}
	if strings.EqualFold(src, dst) {
		return nil, ErrSameOutletTransfer
	}

	items := make([]domain.StockTransferItem, 0, len(in.Items))
	for _, it := range in.Items {
		if it.Quantity <= 0 || strings.TrimSpace(it.ProductID) == "" {
			return nil, ErrInvalidInput
		}
		prod, err := s.repo.GetProductByID(ctx, tenantID, it.ProductID)
		if err != nil {
			return nil, err
		}
		items = append(items, domain.StockTransferItem{
			ProductID: prod.ID,
			SKU:       prod.SKU,
			Quantity:  it.Quantity,
		})
	}

	now := time.Now().UTC()
	tr := domain.StockTransfer{
		ID:                  newID("trf"),
		TransferNumber:      strings.ToUpper(newID("TRF")),
		TenantID:            tenantID,
		SourceOutletID:      src,
		DestinationOutletID: dst,
		Status:              domain.TransferStatusDraft,
		Items:               items,
		Notes:               strings.TrimSpace(in.Notes),
		CreatedByUserID:     userID,
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	if err := s.repo.SaveStockTransfer(ctx, tr); err != nil {
		return nil, err
	}
	return &tr, nil
}

// DispatchStockTransfer mengubah status dokumen dari `DRAFT` ke `IN_TRANSIT`
// serta memotong stok dari cabang asal (`TRANSFER_OUT`).
func (s *InventoryService) DispatchStockTransfer(ctx context.Context, tenantID, userID, transferID string) (*domain.StockTransfer, error) {
	tr, err := s.repo.GetStockTransfer(ctx, tenantID, transferID)
	if err != nil {
		return nil, err
	}
	if tr.Status != domain.TransferStatusDraft {
		return nil, ErrInvalidTransferSt
	}

	// Validasi ketersediaan stok pada cabang asal terlebih dahulu sebelum pemotongan
	for _, it := range tr.Items {
		st, err := s.repo.GetOutletStock(ctx, tenantID, tr.SourceOutletID, it.ProductID, s.cfg.DefaultLowStockThreshold)
		if err != nil {
			return nil, err
		}
		if st.QuantityAvailable < it.Quantity {
			return nil, repository.ErrInsufficientStock
		}
	}

	for _, it := range tr.Items {
		if _, _, err := s.repo.MutateOutletStock(
			ctx,
			tenantID,
			tr.SourceOutletID,
			it.ProductID,
			-it.Quantity,
			newID("mov"),
			domain.MovementTransferOut,
			tr.TransferNumber,
			"Transfer keluar menuju outlet "+tr.DestinationOutletID,
			userID,
			nil,
			s.cfg.DefaultLowStockThreshold,
		); err != nil {
			return nil, err
		}
	}

	now := time.Now().UTC()
	tr.Status = domain.TransferStatusInTransit
	tr.DispatchedAt = &now
	tr.UpdatedAt = now

	if err := s.repo.SaveStockTransfer(ctx, *tr); err != nil {
		return nil, err
	}
	return tr, nil
}

// ReceiveStockTransfer mengubah status dokumen dari `IN_TRANSIT` ke `RECEIVED`
// serta menambahkan stok ke cabang tujuan (`TRANSFER_IN`).
func (s *InventoryService) ReceiveStockTransfer(ctx context.Context, tenantID, userID, transferID string) (*domain.StockTransfer, error) {
	tr, err := s.repo.GetStockTransfer(ctx, tenantID, transferID)
	if err != nil {
		return nil, err
	}
	if tr.Status != domain.TransferStatusInTransit {
		return nil, ErrInvalidTransferSt
	}

	for _, it := range tr.Items {
		if _, _, err := s.repo.MutateOutletStock(
			ctx,
			tenantID,
			tr.DestinationOutletID,
			it.ProductID,
			it.Quantity,
			newID("mov"),
			domain.MovementTransferIn,
			tr.TransferNumber,
			"Transfer masuk dari outlet "+tr.SourceOutletID,
			userID,
			nil,
			s.cfg.DefaultLowStockThreshold,
		); err != nil {
			return nil, err
		}
	}

	now := time.Now().UTC()
	tr.Status = domain.TransferStatusReceived
	tr.ReceivedAt = &now
	tr.UpdatedAt = now

	if err := s.repo.SaveStockTransfer(ctx, *tr); err != nil {
		return nil, err
	}
	return tr, nil
}

// ListStockTransfers mengembalikan seluruh dokumen transfer milik sebuah tenant.
func (s *InventoryService) ListStockTransfers(ctx context.Context, tenantID string) ([]domain.StockTransfer, error) {
	return s.repo.ListStockTransfers(ctx, tenantID)
}
