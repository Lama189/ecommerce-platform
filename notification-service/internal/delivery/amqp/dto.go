package amqp

import "github.com/google/uuid"

type OrderEventMessage struct {
	OrderID       uuid.UUID `json:"order_id"`
	UserID        int64     `json:"user_id"`
	Status        string    `json:"status"`
	TotalAmount   int64     `json:"total_amount"`
	Currency      string    `json:"currency"`
	FailureReason string    `json:"failure_reason,omitempty"`
}
