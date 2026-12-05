package saga

import "github.com/google/uuid"

type ChargeCommandPayload struct {
	CommandID uuid.UUID `json:"command_id"`
	SagaID    uuid.UUID `json:"saga_id"`
	OrderID   uuid.UUID `json:"order_id"`
	Amount    int64     `json:"amount"`
	Currency  string    `json:"currency"`
}

type RefundCommandPayload struct {
	CommandID uuid.UUID `json:"command_id"`
	SagaID    uuid.UUID `json:"saga_id"`
	OrderID   uuid.UUID `json:"order_id"`
}

type PaymentReply struct {
	SagaID        uuid.UUID `json:"saga_id"`
	OrderID       uuid.UUID `json:"order_id"`
	PaymentID     uuid.UUID `json:"payment_id,omitempty"`
	Status        string    `json:"status"`
	Provider      string    `json:"provider,omitempty"`
	ProviderRef   string    `json:"provider_ref,omitempty"`
	FailureReason string    `json:"failure_reason,omitempty"`
}

type OrderNotificationPayload struct {
	OrderID       uuid.UUID `json:"order_id"`
	UserID        int64     `json:"user_id"`
	Status        string    `json:"status"`
	TotalAmount   int64     `json:"total_amount"`
	Currency      string    `json:"currency"`
	FailureReason string    `json:"failure_reason,omitempty"`
}
