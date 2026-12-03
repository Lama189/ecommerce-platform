package payment

import "github.com/google/uuid"

type ChargeCommand struct {
	CommandID uuid.UUID
	SagaID    uuid.UUID
	OrderID   uuid.UUID
	Amount    int64
	Currency  string
}

type RefundCommand struct {
	CommandID uuid.UUID
	SagaID    uuid.UUID
	OrderID   uuid.UUID
}

type SagaReplyPayload struct {
	SagaID        uuid.UUID `json:"saga_id"`
	OrderID       uuid.UUID `json:"order_id"`
	PaymentID     uuid.UUID `json:"payment_id,omitempty"`
	Status        string    `json:"status"`
	FailureReason string    `json:"failure_reason,omitempty"`
}
