package service

import (
	"context"
	"strings"
	"time"

	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
)

// ReserveStockInput merepresentasikan request penguncian stok sementara untuk checkout order POS.
type ReserveStockInput struct {
	OrderID  string                        `json:"order_id"`
	OutletID string                        `json:"outlet_id"`
	Items    []domain.StockReservationItem `json:"items"`
	TTLSecs  int                           `json:"ttl_seconds,omitempty"`
}

// ReserveStockForOrder mengunci stok secara atomik menggunakan Distributed Lock (Redlock)
// agar aman dari kondisi balapan (race condition) saat banyak kasir checkout bersamaan.
func (s *InventoryService) ReserveStockForOrder(ctx context.Context, tenantID string, in ReserveStockInput) (*domain.StockReservation, error) {
	orderID := strings.TrimSpace(in.OrderID)
	outletID := strings.TrimSpace(in.OutletID)
	if tenantID == "" || orderID == "" || outletID == "" || len(in.Items) == 0 {
		return nil, ErrInvalidInput
	}

	for _, it := range in.Items {
		if strings.TrimSpace(it.ProductID) == "" || it.Quantity <= 0 {
			return nil, ErrInvalidInput
		}
	}

	lockCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	resourceKey := "redlock:stock:" + tenantID + ":" + outletID
	lease, err := s.locker.Acquire(lockCtx, resourceKey, 5*time.Second)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = s.locker.Release(context.Background(), lease)
	}()

	ttl := 15 * time.Minute
	if in.TTLSecs > 0 {
		ttl = time.Duration(in.TTLSecs) * time.Second
	}

	res := domain.StockReservation{
		ID:        newID("res"),
		OrderID:   orderID,
		TenantID:  tenantID,
		OutletID:  outletID,
		Items:     in.Items,
		ExpiresAt: time.Now().UTC().Add(ttl),
	}

	return s.repo.ReserveStock(ctx, res)
}

// CommitStockReservation memfinalisasi reservasi stok saat pembayaran telah terverifikasi.
func (s *InventoryService) CommitStockReservation(ctx context.Context, tenantID, reservationID string) (*domain.StockReservation, error) {
	if tenantID == "" || strings.TrimSpace(reservationID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.CommitReservation(ctx, tenantID, strings.TrimSpace(reservationID))
}

// ReleaseStockReservation melepaskan kembali stok yang dikunci sementara (Compensating Transaction).
func (s *InventoryService) ReleaseStockReservation(ctx context.Context, tenantID, reservationID string) (*domain.StockReservation, error) {
	if tenantID == "" || strings.TrimSpace(reservationID) == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.ReleaseReservation(ctx, tenantID, strings.TrimSpace(reservationID))
}

// ReleaseReservationByOrderID melepaskan penguncian stok berdasarkan OrderID (dipanggil oleh SAGA event consumer).
func (s *InventoryService) ReleaseReservationByOrderID(ctx context.Context, tenantID, orderID string) (*domain.StockReservation, error) {
	res, err := s.repo.GetReservationByOrderID(ctx, tenantID, strings.TrimSpace(orderID))
	if err != nil {
		return nil, err
	}
	return s.repo.ReleaseReservation(ctx, tenantID, res.ID)
}

// CommitReservationByOrderID memfinalisasi reservasi stok berdasarkan OrderID (dipanggil saat payment.succeeded).
func (s *InventoryService) CommitReservationByOrderID(ctx context.Context, tenantID, orderID string) (*domain.StockReservation, error) {
	res, err := s.repo.GetReservationByOrderID(ctx, tenantID, strings.TrimSpace(orderID))
	if err != nil {
		return nil, err
	}
	return s.repo.CommitReservation(ctx, tenantID, res.ID)
}
