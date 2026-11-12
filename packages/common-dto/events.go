package commondto

import "time"

// Routing keys standar pada exchange RabbitMQ "omniflow.events".
const (
	EventTenantCreated          = "tenant.created"
	EventUserRegistered         = "user.registered"
	EventOrderCreated           = "order.created"
	EventOrderCancelled         = "order.cancelled"
	EventStockReserved          = "inventory.stock_reserved"
	EventStockReservationFailed = "inventory.stock_reservation_failed"
	EventPaymentSucceeded       = "payment.succeeded"
	EventPaymentFailed          = "payment.failed"
)

// EventEnvelope adalah bungkus standar pesan event antar microservice (SAGA Pattern).
type EventEnvelope[T any] struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	SourceService string    `json:"source_service"`
	TenantID      string    `json:"tenant_id"`
	CorrelationID string    `json:"correlation_id"`
	OccurredAt    time.Time `json:"occurred_at"`
	Payload       T         `json:"payload"`
}

// OrderItemDTO merepresentasikan item dalam transaksi POS.
type OrderItemDTO struct {
	ProductID string  `json:"product_id"`
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
}

// OrderCreatedPayload dikirim oleh order-service saat kasir membuat checkout baru.
type OrderCreatedPayload struct {
	OrderID       string         `json:"order_id"`
	OutletID      string         `json:"outlet_id"`
	CashierUserID string         `json:"cashier_user_id"`
	PaymentMethod string         `json:"payment_method"`
	TotalAmount   float64        `json:"total_amount"`
	Items         []OrderItemDTO `json:"items"`
}

// StockReservedPayload dikirim oleh inventory-service saat stok berhasil dikunci.
type StockReservedPayload struct {
	OrderID       string `json:"order_id"`
	OutletID      string `json:"outlet_id"`
	ReservationID string `json:"reservation_id"`
}

// PaymentCompletedPayload dikirim oleh payment-service saat pembayaran terverifikasi.
type PaymentCompletedPayload struct {
	OrderID            string    `json:"order_id"`
	PaymentID          string    `json:"payment_id"`
	GatewayReferenceID string    `json:"gateway_reference_id"`
	AmountPaid         float64   `json:"amount_paid"`
	Method             string    `json:"method"`
	PaidAt             time.Time `json:"paid_at"`
}
