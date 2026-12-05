package provider

import (
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
)

type CheckoutRequestDTO struct {
	OrderID  uuid.UUID
	UserID   int64
	Provider domain.PaymentProvider
	Locale   string
}

type CheckoutResponseDTO struct {
	OrderID     uuid.UUID
	Provider    domain.PaymentProvider
	CheckoutURL string
}

type PaymeRPCRequest struct {
	ID     any            `json:"id"`
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

type PaymeRPCResponse struct {
	ID     any            `json:"id"`
	Result any            `json:"result,omitempty"`
	Error  *PaymeRPCError `json:"error,omitempty"`
}

type PaymeRPCError struct {
	Code    int               `json:"code"`
	Message map[string]string `json:"message"`
	Data    string            `json:"data,omitempty"`
}

type ClickFormRequest struct {
	ClickTransID      string
	ServiceID         string
	ClickPaydocID     string
	MerchantTransID   string
	MerchantPrepareID string
	Amount            string
	Action            string
	Error             string
	ErrorNote         string
	SignTime          string
	SignString        string
}

type ClickResponse struct {
	ClickTransID      *int64
	MerchantTransID   string
	MerchantPrepareID string
	MerchantConfirmID string
	Error             int
	ErrorNote         string
}

type SagaReplyPayload struct {
	SagaID        uuid.UUID `json:"saga_id"`
	OrderID       uuid.UUID `json:"order_id"`
	PaymentID     uuid.UUID `json:"payment_id,omitempty"`
	Status        string    `json:"status"`
	Provider      string    `json:"provider,omitempty"`
	ProviderRef   string    `json:"provider_ref,omitempty"`
	FailureReason string    `json:"failure_reason,omitempty"`
}
