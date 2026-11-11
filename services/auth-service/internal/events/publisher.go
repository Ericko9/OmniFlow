// Package events menyediakan producer pesan domain untuk auth-service ke exchange RabbitMQ "omniflow.events".
package events

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
)

const (
	// DefaultExchangeName adalah nama topic exchange utama pada cluster RabbitMQ OmniFlow.
	DefaultExchangeName = "omniflow.events"
	// SourceServiceName mengidentifikasi asal pesan domain.
	SourceServiceName = "auth-service"
)

// PublishedMessage merepresentasikan rekaman pesan AMQP yang telah dipublikasikan ke broker/outbox.
type PublishedMessage struct {
	Exchange    string    `json:"exchange"`
	RoutingKey  string    `json:"routing_key"`
	EventID     string    `json:"event_id"`
	TenantID    string    `json:"tenant_id"`
	Body        []byte    `json:"body"`
	PublishedAt time.Time `json:"published_at"`
}

// EventPublisher mendefinisikan kontrak penerbitan domain event dari auth-service.
type EventPublisher interface {
	PublishTenantCreated(ctx context.Context, payload commondto.TenantCreatedPayload) error
	PublishUserRegistered(ctx context.Context, payload commondto.UserRegisteredPayload) error
}

// BrokerEventPublisher mengimplementasikan producer RabbitMQ dengan dukungan Outbox buffer thread-safe.
type BrokerEventPublisher struct {
	mu          sync.RWMutex
	brokerURL   string
	exchange    string
	outboxQueue []PublishedMessage
}

// NewBrokerEventPublisher membuat instance publisher dengan target AMQP broker URL.
func NewBrokerEventPublisher(brokerURL string) *BrokerEventPublisher {
	return &BrokerEventPublisher{
		brokerURL:   brokerURL,
		exchange:    DefaultExchangeName,
		outboxQueue: make([]PublishedMessage, 0, 32),
	}
}

// PublishTenantCreated menerbitkan event `tenant.created` saat organisasi baru selesai didaftarkan.
func (p *BrokerEventPublisher) PublishTenantCreated(ctx context.Context, payload commondto.TenantCreatedPayload) error {
	envelope := commondto.EventEnvelope[commondto.TenantCreatedPayload]{
		EventID:       generateEventID(),
		EventType:     commondto.EventTenantCreated,
		SourceService: SourceServiceName,
		TenantID:      payload.TenantID,
		CorrelationID: correlationFromContext(ctx, payload.TenantID),
		OccurredAt:    time.Now().UTC(),
		Payload:       payload,
	}
	return p.publish(commondto.EventTenantCreated, envelope.EventID, payload.TenantID, envelope)
}

// PublishUserRegistered menerbitkan event `user.registered` saat pemilik atau staf baru dibuat.
func (p *BrokerEventPublisher) PublishUserRegistered(ctx context.Context, payload commondto.UserRegisteredPayload) error {
	envelope := commondto.EventEnvelope[commondto.UserRegisteredPayload]{
		EventID:       generateEventID(),
		EventType:     commondto.EventUserRegistered,
		SourceService: SourceServiceName,
		TenantID:      payload.TenantID,
		CorrelationID: correlationFromContext(ctx, payload.UserID),
		OccurredAt:    time.Now().UTC(),
		Payload:       payload,
	}
	return p.publish(commondto.EventUserRegistered, envelope.EventID, payload.TenantID, envelope)
}

// PublishedMessages mengembalikan salinan seluruh pesan domain yang telah dipublikasikan (berguna untuk audit & pengujian).
func (p *BrokerEventPublisher) PublishedMessages() []PublishedMessage {
	p.mu.RLock()
	defer p.mu.RUnlock()

	copied := make([]PublishedMessage, len(p.outboxQueue))
	copy(copied, p.outboxQueue)
	return copied
}

func (p *BrokerEventPublisher) publish(routingKey, eventID, tenantID string, envelope any) error {
	raw, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	p.outboxQueue = append(p.outboxQueue, PublishedMessage{
		Exchange:    p.exchange,
		RoutingKey:  routingKey,
		EventID:     eventID,
		TenantID:    tenantID,
		Body:        raw,
		PublishedAt: time.Now().UTC(),
	})
	return nil
}

func correlationFromContext(ctx context.Context, fallback string) string {
	if ctx != nil {
		if v, ok := ctx.Value("request_id").(string); ok && v != "" {
			return v
		}
	}
	return "corr-" + fallback
}

func generateEventID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "evt-" + hex.EncodeToString(b)
}
