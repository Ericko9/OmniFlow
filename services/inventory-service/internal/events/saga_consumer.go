// Package events mengimplementasikan SAGA Choreography Consumer & Producer pada inventory-service.
// Mendengarkan event `order.created`, `order.cancelled`, dan `payment.succeeded`, serta
// menerbitkan `inventory.stock_reserved` atau `inventory.stock_reservation_failed`.
package events

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/domain"
	"github.com/Ericko9/OmniFlow/services/inventory-service/internal/service"
)

const (
	ExchangeName      = "omniflow.events"
	QueueName         = "inventory.order_events.q"
	SourceServiceName = "inventory-service"
)

// PublishedEvent merepresentasikan pesan keluar dari inventory-service menuju exchange RabbitMQ.
type PublishedEvent struct {
	Exchange    string    `json:"exchange"`
	RoutingKey  string    `json:"routing_key"`
	EventID     string    `json:"event_id"`
	TenantID    string    `json:"tenant_id"`
	Body        []byte    `json:"body"`
	PublishedAt time.Time `json:"published_at"`
}

// SagaEventCoordinator menangani konsumsi pesan masuk dan penerbitan balasan SAGA untuk inventaris.
type SagaEventCoordinator struct {
	mu        sync.RWMutex
	svc       *service.InventoryService
	published []PublishedEvent
}

// NewSagaEventCoordinator membuat instance koordinator event SAGA untuk inventory-service.
func NewSagaEventCoordinator(svc *service.InventoryService) *SagaEventCoordinator {
	return &SagaEventCoordinator{
		svc:       svc,
		published: make([]PublishedEvent, 0, 32),
	}
}

// HandleOrderCreated memproses event `order.created`: mencoba melakukan reservasi stok atomik,
// lalu membalas dengan `inventory.stock_reserved` atau `inventory.stock_reservation_failed`.
func (c *SagaEventCoordinator) HandleOrderCreated(ctx context.Context, env commondto.EventEnvelope[commondto.OrderCreatedPayload]) error {
	items := make([]domain.StockReservationItem, 0, len(env.Payload.Items))
	for _, it := range env.Payload.Items {
		items = append(items, domain.StockReservationItem{
			ProductID: it.ProductID,
			SKU:       it.SKU,
			Quantity:  it.Quantity,
		})
	}

	res, err := c.svc.ReserveStockForOrder(ctx, env.TenantID, service.ReserveStockInput{
		OrderID:  env.Payload.OrderID,
		OutletID: env.Payload.OutletID,
		Items:    items,
	})
	if err != nil {
		failEnv := commondto.EventEnvelope[commondto.StockReservationFailedPayload]{
			EventID:       newEventID(),
			EventType:     commondto.EventStockReservationFailed,
			SourceService: SourceServiceName,
			TenantID:      env.TenantID,
			CorrelationID: env.CorrelationID,
			OccurredAt:    time.Now().UTC(),
			Payload: commondto.StockReservationFailedPayload{
				OrderID:  env.Payload.OrderID,
				OutletID: env.Payload.OutletID,
				Reason:   err.Error(),
			},
		}
		return c.emit(commondto.EventStockReservationFailed, failEnv.EventID, env.TenantID, failEnv)
	}

	okEnv := commondto.EventEnvelope[commondto.StockReservedPayload]{
		EventID:       newEventID(),
		EventType:     commondto.EventStockReserved,
		SourceService: SourceServiceName,
		TenantID:      env.TenantID,
		CorrelationID: env.CorrelationID,
		OccurredAt:    time.Now().UTC(),
		Payload: commondto.StockReservedPayload{
			OrderID:       res.OrderID,
			OutletID:      res.OutletID,
			ReservationID: res.ID,
		},
	}
	return c.emit(commondto.EventStockReserved, okEnv.EventID, env.TenantID, okEnv)
}

// HandleOrderCancelled memproses event `order.cancelled` (Compensating Transaction SAGA)
// dengan melepaskan kembali stok yang dikunci sementara (`ReleaseReservationByOrderID`).
func (c *SagaEventCoordinator) HandleOrderCancelled(ctx context.Context, env commondto.EventEnvelope[commondto.OrderCancelledPayload]) error {
	_, err := c.svc.ReleaseReservationByOrderID(ctx, env.TenantID, env.Payload.OrderID)
	return err
}

// HandlePaymentSucceeded memproses event `payment.succeeded` dengan memfinalisasi pemotongan stok (`CommitReservationByOrderID`).
func (c *SagaEventCoordinator) HandlePaymentSucceeded(ctx context.Context, env commondto.EventEnvelope[commondto.PaymentCompletedPayload]) error {
	_, err := c.svc.CommitReservationByOrderID(ctx, env.TenantID, env.Payload.OrderID)
	return err
}

// PublishedEvents mengembalikan daftar seluruh event keluar yang telah dipublikasikan oleh koordinator.
func (c *SagaEventCoordinator) PublishedEvents() []PublishedEvent {
	c.mu.RLock()
	defer c.mu.RUnlock()

	copied := make([]PublishedEvent, len(c.published))
	copy(copied, c.published)
	return copied
}

func (c *SagaEventCoordinator) emit(routingKey, eventID, tenantID string, envelope any) error {
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.published = append(c.published, PublishedEvent{
		Exchange:    ExchangeName,
		RoutingKey:  routingKey,
		EventID:     eventID,
		TenantID:    tenantID,
		Body:        raw,
		PublishedAt: time.Now().UTC(),
	})
	return nil
}

func newEventID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "evt-" + hex.EncodeToString(b)
}
