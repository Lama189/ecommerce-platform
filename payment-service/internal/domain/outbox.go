package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type AggregateType string
type EventType string

const (
	AggregateTypePayment AggregateType = "payment"
)

const (
	EventTypePaymentSucceeded         EventType = "payment.succeeded"
	EventTypePaymentFailed            EventType = "payment.failed"
	EventTypePaymentRefunded          EventType = "payment.refunded"
	EventTypeSagaReplyPaymentCharged  EventType = "saga.reply.payment.charged"
	EventTypeSagaReplyPaymentFailed   EventType = "saga.reply.payment.failed"
	EventTypeSagaReplyPaymentRefunded EventType = "saga.reply.payment.refunded"
)

type Event struct {
	ID            uuid.UUID
	AggregateType AggregateType
	AggregateID   uuid.UUID
	EventType     EventType
	Payload       []byte
	TraceContext  []byte
	CreatedAt     time.Time
	ProcessedAt   *time.Time
	LockedUntil   *time.Time
	LockedBy      string
	RetryCount    int
	LastError     string
}

func NewOutboxEvent(aggregateID uuid.UUID, eventType EventType, payload any) (*Event, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal outbox payload: %w", err)
	}
	return &Event{
		ID:            uuid.New(),
		AggregateType: AggregateTypePayment,
		AggregateID:   aggregateID,
		EventType:     eventType,
		Payload:       data,
		CreatedAt:     time.Now().UTC(),
	}, nil
}
