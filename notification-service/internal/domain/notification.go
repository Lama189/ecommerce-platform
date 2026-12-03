package domain

import "github.com/google/uuid"

type OrderEventType string

const (
	OrderEventConfirmed OrderEventType = "order.confirmed"
	OrderEventCancelled OrderEventType = "order.cancelled"
)

type OrderNotification struct {
	OrderID       uuid.UUID
	UserID        int64
	EventType     OrderEventType
	Status        string
	TotalAmount   int64
	Currency      string
	FailureReason string
}
