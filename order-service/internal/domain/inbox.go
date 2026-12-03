package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ProcessedEvent struct {
	EventID   uuid.UUID
	EventType string
	CreatedAt time.Time
}

func NewProcessedEvent(eventID uuid.UUID, eventType string) (*ProcessedEvent, error) {
	if eventID == uuid.Nil {
		return nil, fmt.Errorf("%w: event id is required", ErrInvalidInput)
	}
	if eventType == "" {
		return nil, fmt.Errorf("%w: event type is required", ErrInvalidInput)
	}
	return &ProcessedEvent{
		EventID:   eventID,
		EventType: eventType,
		CreatedAt: time.Now().UTC(),
	}, nil
}
