// Package domain mendefinisikan model bisnis untuk Katalog Produk, Multi-Outlet Stok,
// Mutasi Gudang (Stock In / Adjustment), dan Transfer Antar Cabang (Stock Transfer).
package domain

import "time"

// StockMovementType mendefinisikan jenis mutasi stok di buku besar inventaris (ledger).
type StockMovementType string

const (
	MovementStockIn     StockMovementType = "STOCK_IN"
	MovementAdjustment  StockMovementType = "ADJUSTMENT"
	MovementTransferOut StockMovementType = "TRANSFER_OUT"
	MovementTransferIn  StockMovementType = "TRANSFER_IN"
	MovementSaleReserve StockMovementType = "SALE_RESERVE"
)

// StockTransferStatus mendefinisikan siklus hidup pengiriman stok antar cabang/outlet.
type StockTransferStatus string

const (
	TransferStatusDraft     StockTransferStatus = "DRAFT"
	TransferStatusInTransit StockTransferStatus = "IN_TRANSIT"
	TransferStatusReceived  StockTransferStatus = "RECEIVED"
	TransferStatusCancelled StockTransferStatus = "CANCELLED"
)

// ReservationStatus mendefinisikan status penguncian stok sementara untuk transaksi POS (SAGA Pattern).
type ReservationStatus string

const (
	ReservationStatusReserved  ReservationStatus = "RESERVED"
	ReservationStatusCommitted ReservationStatus = "COMMITTED"
	ReservationStatusReleased  ReservationStatus = "RELEASED"
)

// StockReservationItem merepresentasikan rincian item produk yang dikunci saat checkout.
type StockReservationItem struct {
	ProductID string `json:"product_id"`
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
}

// StockReservation merepresentasikan penguncian stok sementara selama pembayaran sedang diproses.
type StockReservation struct {
	ID          string                 `json:"id"`
	OrderID     string                 `json:"order_id"`
	TenantID    string                 `json:"tenant_id"`
	OutletID    string                 `json:"outlet_id"`
	Status      ReservationStatus      `json:"status"`
	Items       []StockReservationItem `json:"items"`
	ExpiresAt   time.Time              `json:"expires_at"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// Category merepresentasikan kategori pengelompokan produk per tenant.
type Category struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Product merepresentasikan produk master pada katalog POS & ERP.
type Product struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	CategoryID     string    `json:"category_id"`
	UnitCode       string    `json:"unit_code"`
	SKU            string    `json:"sku"`
	Barcode        string    `json:"barcode"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	ImageURL       string    `json:"image_url"`
	CostPrice      float64   `json:"cost_price"`
	SellingPrice   float64   `json:"selling_price"`
	TrackInventory bool      `json:"track_inventory"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// OutletStock merepresentasikan posisi stok produk spesifik pada satu cabang/gudang (outlet).
type OutletStock struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	OutletID          string    `json:"outlet_id"`
	ProductID         string    `json:"product_id"`
	SKU               string    `json:"sku"`
	ProductName       string    `json:"product_name"`
	QuantityOnHand    int       `json:"quantity_on_hand"`
	QuantityReserved  int       `json:"quantity_reserved"`
	QuantityAvailable int       `json:"quantity_available"`
	LowStockThreshold int       `json:"low_stock_threshold"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// StockMovement merepresentasikan jejak audit (audit trail) setiap perubahan kuantitas stok.
type StockMovement struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	OutletID       string            `json:"outlet_id"`
	ProductID      string            `json:"product_id"`
	MovementType   StockMovementType `json:"movement_type"`
	QuantityDelta  int               `json:"quantity_delta"`
	BalanceBefore  int               `json:"balance_before"`
	BalanceAfter   int               `json:"balance_after"`
	ReferenceNo    string            `json:"reference_no"`
	Notes          string            `json:"notes"`
	PerformedByUID string            `json:"performed_by_user_id"`
	CreatedAt      time.Time         `json:"created_at"`
}

// StockTransferItem merepresentasikan baris produk dalam pengiriman antar cabang.
type StockTransferItem struct {
	ProductID string `json:"product_id"`
	SKU       string `json:"sku"`
	Quantity  int    `json:"quantity"`
}

// StockTransfer merepresentasikan dokumen mutasi barang dari cabang asal ke cabang tujuan.
type StockTransfer struct {
	ID                  string              `json:"id"`
	TransferNumber      string              `json:"transfer_number"`
	TenantID            string              `json:"tenant_id"`
	SourceOutletID      string              `json:"source_outlet_id"`
	DestinationOutletID string              `json:"destination_outlet_id"`
	Status              StockTransferStatus `json:"status"`
	Items               []StockTransferItem `json:"items"`
	Notes               string              `json:"notes"`
	CreatedByUserID     string              `json:"created_by_user_id"`
	DispatchedAt        *time.Time          `json:"dispatched_at,omitempty"`
	ReceivedAt          *time.Time          `json:"received_at,omitempty"`
	CreatedAt           time.Time           `json:"created_at"`
	UpdatedAt           time.Time           `json:"updated_at"`
}
