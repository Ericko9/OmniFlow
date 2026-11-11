package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
)

func orderResKey(tenantID, orderID string) string {
	return tenantID + ":" + orderID
}

// ReserveStock mengunci kuantitas stok (`QuantityReserved`) secara atomik untuk seluruh item dalam satu transaksi.
// Jika salah satu item tidak mencukupi (`QuantityAvailable < Quantity`), tidak ada satu pun stok yang dikunci (all-or-nothing).
func (r *MemoryInventoryRepository) ReserveStock(_ context.Context, res domain.StockReservation) (*domain.StockReservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	oKey := orderResKey(res.TenantID, res.OrderID)
	if existingID, exists := r.orderReservations[oKey]; exists {
		if existing, ok := r.reservations[existingID]; ok {
			copied := existing
			return &copied, nil
		}
	}

	// Pass 1: Validasi seluruh item tersedia di cabang terkait
	for _, it := range res.Items {
		prod, ok := r.products[it.ProductID]
		if !ok || prod.TenantID != res.TenantID {
			return nil, ErrProductNotFound
		}

		sKey := stockKey(res.TenantID, res.OutletID, it.ProductID)
		st, exists := r.stocks[sKey]
		if !exists || st.QuantityAvailable < it.Quantity {
			return nil, ErrInsufficientStock
		}
	}

	// Pass 2: Kunci stok secara atomik
	now := time.Now().UTC()
	for idx, it := range res.Items {
		prod := r.products[it.ProductID]
		res.Items[idx].SKU = prod.SKU

		sKey := stockKey(res.TenantID, res.OutletID, it.ProductID)
		st := r.stocks[sKey]
		st.QuantityReserved += it.Quantity
		st.QuantityAvailable = st.QuantityOnHand - st.QuantityReserved
		st.UpdatedAt = now
		r.stocks[sKey] = st
	}

	res.Status = domain.ReservationStatusReserved
	res.CreatedAt = now
	res.UpdatedAt = now
	r.reservations[res.ID] = res
	r.orderReservations[oKey] = res.ID

	copied := res
	return &copied, nil
}

// CommitReservation memfinalisasi pemotongan stok (`QuantityOnHand` & `QuantityReserved` dikurangi)
// setelah pembayaran transaksi POS berhasil dikonfirmasi.
func (r *MemoryInventoryRepository) CommitReservation(_ context.Context, tenantID, reservationID string) (*domain.StockReservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	res, ok := r.reservations[reservationID]
	if !ok || res.TenantID != tenantID {
		return nil, ErrReservationNotFound
	}
	if res.Status == domain.ReservationStatusCommitted {
		copied := res
		return &copied, nil
	}
	if res.Status != domain.ReservationStatusReserved {
		return nil, ErrInsufficientStock
	}

	now := time.Now().UTC()
	for idx, it := range res.Items {
		sKey := stockKey(res.TenantID, res.OutletID, it.ProductID)
		st, exists := r.stocks[sKey]
		if !exists || st.QuantityReserved < it.Quantity || st.QuantityOnHand < it.Quantity {
			return nil, ErrInsufficientStock
		}

		before := st.QuantityOnHand
		st.QuantityOnHand -= it.Quantity
		st.QuantityReserved -= it.Quantity
		st.QuantityAvailable = st.QuantityOnHand - st.QuantityReserved
		st.UpdatedAt = now
		r.stocks[sKey] = st

		r.movements = append(r.movements, domain.StockMovement{
			ID:             fmt.Sprintf("mov-sale-%s-%d", res.ID, idx),
			TenantID:       res.TenantID,
			OutletID:       res.OutletID,
			ProductID:      it.ProductID,
			MovementType:   domain.MovementSaleReserve,
			QuantityDelta:  -it.Quantity,
			BalanceBefore:  before,
			BalanceAfter:   st.QuantityOnHand,
			ReferenceNo:    res.OrderID,
			Notes:          "Finalisasi penjualan POS untuk order " + res.OrderID,
			PerformedByUID: "system-saga",
			CreatedAt:      now,
		})
	}

	res.Status = domain.ReservationStatusCommitted
	res.UpdatedAt = now
	r.reservations[res.ID] = res

	copied := res
	return &copied, nil
}

// ReleaseReservation membatalkan penguncian stok sementara (`QuantityReserved` dikembalikan ke `QuantityAvailable`)
// saat order dibatalkan atau pembayaran gagal (Compensating Transaction SAGA).
func (r *MemoryInventoryRepository) ReleaseReservation(_ context.Context, tenantID, reservationID string) (*domain.StockReservation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	res, ok := r.reservations[reservationID]
	if !ok || res.TenantID != tenantID {
		return nil, ErrReservationNotFound
	}
	if res.Status == domain.ReservationStatusReleased {
		copied := res
		return &copied, nil
	}
	if res.Status != domain.ReservationStatusReserved {
		return nil, ErrInsufficientStock
	}

	now := time.Now().UTC()
	for _, it := range res.Items {
		sKey := stockKey(res.TenantID, res.OutletID, it.ProductID)
		if st, exists := r.stocks[sKey]; exists {
			if st.QuantityReserved >= it.Quantity {
				st.QuantityReserved -= it.Quantity
			} else {
				st.QuantityReserved = 0
			}
			st.QuantityAvailable = st.QuantityOnHand - st.QuantityReserved
			st.UpdatedAt = now
			r.stocks[sKey] = st
		}
	}

	res.Status = domain.ReservationStatusReleased
	res.UpdatedAt = now
	r.reservations[res.ID] = res

	copied := res
	return &copied, nil
}

// GetReservationByOrderID mencari reservasi stok aktif berdasarkan OrderID.
func (r *MemoryInventoryRepository) GetReservationByOrderID(_ context.Context, tenantID, orderID string) (*domain.StockReservation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	resID, ok := r.orderReservations[orderResKey(tenantID, orderID)]
	if !ok {
		return nil, ErrReservationNotFound
	}
	res, exists := r.reservations[resID]
	if !exists {
		return nil, ErrReservationNotFound
	}
	copied := res
	return &copied, nil
}
