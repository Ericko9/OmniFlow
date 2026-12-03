package events_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
	"github.com/Ericko9/OmniFlow/services/auth-service/internal/events"
)

func TestBrokerEventPublisher_PublishTenantAndUserEvents(t *testing.T) {
	pub := events.NewBrokerEventPublisher("amqp://localhost:5672/%2fomniflow")
	ctx := context.Background()

	now := time.Now().UTC()
	err := pub.PublishTenantCreated(ctx, commondto.TenantCreatedPayload{
		TenantID:         "tnt-001",
		TenantName:       "Roastery Nusantara",
		TenantSlug:       "roastery-nusantara",
		BusinessType:     "FNB",
		SubscriptionPlan: "PRO",
		DefaultOutletID:  "out-001",
		OwnerUserID:      "usr-001",
		OwnerEmail:       "owner@roastery.id",
		CreatedAt:        now,
	})
	if err != nil {
		t.Fatalf("PublishTenantCreated failed: %v", err)
	}

	err = pub.PublishUserRegistered(ctx, commondto.UserRegisteredPayload{
		UserID:          "usr-002",
		TenantID:        "tnt-001",
		DefaultOutletID: "out-001",
		FullName:        "Kasir Shift Pagi",
		Email:           "kasir@roastery.id",
		Role:            "CASHIER",
		RegisteredAt:    now,
	})
	if err != nil {
		t.Fatalf("PublishUserRegistered failed: %v", err)
	}

	msgs := pub.PublishedMessages()
	if len(msgs) != 2 {
		t.Fatalf("expected 2 published messages, got %d", len(msgs))
	}

	if msgs[0].RoutingKey != commondto.EventTenantCreated || msgs[0].Exchange != events.DefaultExchangeName {
		t.Fatalf("unexpected first message routing key or exchange: %+v", msgs[0])
	}

	var tenantEnv commondto.EventEnvelope[commondto.TenantCreatedPayload]
	if err := json.Unmarshal(msgs[0].Body, &tenantEnv); err != nil {
		t.Fatalf("failed to unmarshal tenant.created envelope: %v", err)
	}
	if tenantEnv.Payload.TenantSlug != "roastery-nusantara" || tenantEnv.SourceService != "auth-service" {
		t.Fatalf("unexpected tenant envelope payload: %+v", tenantEnv)
	}

	if msgs[1].RoutingKey != commondto.EventUserRegistered {
		t.Fatalf("unexpected second message routing key: %s", msgs[1].RoutingKey)
	}

	var userEnv commondto.EventEnvelope[commondto.UserRegisteredPayload]
	if err := json.Unmarshal(msgs[1].Body, &userEnv); err != nil {
		t.Fatalf("failed to unmarshal user.registered envelope: %v", err)
	}
	if userEnv.Payload.Role != "CASHIER" || userEnv.TenantID != "tnt-001" {
		t.Fatalf("unexpected user envelope payload: %+v", userEnv)
	}
}
