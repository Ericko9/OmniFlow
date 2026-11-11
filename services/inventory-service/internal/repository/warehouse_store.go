package repository

import (
	"context"
	"time"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
)

func stockKey(tenantID, outletID, productID string) string {
	return tenantID + ":" + outletID + ":" + productID
}

// GetOutletStock mengambil posisi stok satu produk pada cabang tertentu.
func (r *MemoryInventoryRepository) GetOutletStock(_ context.Context, tenantID, outletID, productID string, defaultThreshold int) (*domain.OutletStock, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	prod, ok := r.products[productID]
	if !ok || prod.TenantID != tenantID {
		return nil, ErrProductNotFound
	}

	key := stockKey(tenantID, outletID, productID)
	st, exists := r.stocks[key]
	if !exists {
		return &domain.OutletStock{
			ID:                "stk-" + outletID + "-" + productID,
			TenantID:          tenantID,
			OutletID:          outletID,
			ProductID:         productID,
			SKU:               prod.SKU,
			ProductName:       prod.Name,
			QuantityOnHand:    0,
			QuantityReserved:  0,
			QuantityAvailable: 0,
			LowStockThreshold: defaultThreshold,
			UpdatedAt:         prod.UpdatedAt,
		}, nil
	}
	copied := st
	return &copied, nil
}

// ListOutletStocks mengembalikan seluruh posisi stok pada satu cabang (outlet).
func (r *MemoryInventoryRepository) ListOutletStocks(_ context.Context, tenantID, outletID string) ([]domain.OutletStock, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.OutletStock, 0)
	for _, st := range r.stocks {
		if st.TenantID != tenantID {
			continue
		}
		if outletID != "" && st.OutletID != outletID {
			continue
		}
		out = append(out, st)
	}
	return out, nil
}

// MutateOutletStock menerapkan perubahan kuantitas stok secara atomik dan mencatat StockMovement.
func (r *MemoryInventoryRepository) MutateOutletStock(
	_ context.Context,
	tenantID, outletID, productID string,
	delta int,
	movementID string,
	mType domain.StockMovementType,
	refNo, notes, userID string,
	thresholdOverride *int,
	defaultThreshold int,
) (*domain.OutletStock, *domain.StockMovement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	prod, ok := r.products[productID]
	if !ok || prod.TenantID != tenantID {
		return nil, nil, ErrProductNotFound
	}

	now := time.Now().UTC()
	key := stockKey(tenantID, outletID, productID)
	st, exists := r.stocks[key]
	if !exists {
		st = domain.OutletStock{
			ID:                "stk-" + outletID + "-" + productID,
			TenantID:          tenantID,
			OutletID:          outletID,
			ProductID:         productID,
			SKU:               prod.SKU,
			ProductName:       prod.Name,
			QuantityOnHand:    0,
			QuantityReserved:  0,
			QuantityAvailable: 0,
			LowStockThreshold: defaultThreshold,
			UpdatedAt:         now,
		}
	}

	before := st.QuantityOnHand
	after := before + delta
	if after < st.QuantityReserved || after < 0 {
		return nil, nil, ErrInsufficientStock
	}

	st.QuantityOnHand = after
	st.QuantityAvailable = st.QuantityOnHand - st.QuantityReserved
	if thresholdOverride != nil && *thresholdOverride >= 0 {
		st.LowStockThreshold = *thresholdOverride
	}
	st.UpdatedAt = now
	r.stocks[key] = st

	mov := domain.StockMovement{
		ID:             movementID,
		TenantID:       tenantID,
		OutletID:       outletID,
		ProductID:      productID,
		MovementType:   mType,
		QuantityDelta:  delta,
		BalanceBefore:  before,
		BalanceAfter:   after,
		ReferenceNo:    refNo,
		Notes:          notes,
		PerformedByUID: userID,
		CreatedAt:      now,
	}
	r.movements = append(r.movements, mov)

	copiedSt := st
	copiedMov := mov
	return &copiedSt, &copiedMov, nil
}

// ListStockMovements mengambil riwayat mutasi stok (audit ledger) untuk satu cabang.
func (r *MemoryInventoryRepository) ListStockMovements(_ context.Context, tenantID, outletID string) ([]domain.StockMovement, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.StockMovement, 0)
	for _, m := range r.movements {
		if m.TenantID != tenantID {
			continue
		}
		if outletID != "" && m.OutletID != outletID {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

// SaveStockTransfer menyimpan atau memperbarui dokumen transfer stok antar cabang.
func (r *MemoryInventoryRepository) SaveStockTransfer(_ context.Context, tr domain.StockTransfer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.transfers[tr.ID] = tr
	return nil
}

// GetStockTransfer mengambil dokumen transfer stok berdasarkan ID dan TenantID.
func (r *MemoryInventoryRepository) GetStockTransfer(_ context.Context, tenantID, transferID string) (*domain.StockTransfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tr, ok := r.transfers[transferID]
	if !ok || tr.TenantID != tenantID {
		return nil, ErrTransferNotFound
	}
	copied := tr
	return &copied, nil
}

// ListStockTransfers mengembalikan seluruh dokumen transfer milik sebuah tenant.
func (r *MemoryInventoryRepository) ListStockTransfers(_ context.Context, tenantID string) ([]domain.StockTransfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]domain.StockTransfer, 0)
	for _, tr := range r.transfers {
		if tr.TenantID == tenantID {
			out = append(out, tr)
		}
	}
	return out, nil
}
