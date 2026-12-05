package payment

import (
	"time"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
)

type PaymentDTO struct {
	ID                string    `json:"id"`
	OrderID           string    `json:"orderId"`
	Amount            int64     `json:"amount"`
	Currency          string    `json:"currency"`
	Status            string    `json:"status"`
	Provider          string    `json:"provider,omitempty"`
	ProviderReference string    `json:"providerReference,omitempty"`
	FailureReason     string    `json:"failureReason,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type CheckoutRequestDTO struct {
	OrderID  string `json:"orderId"`
	Provider string `json:"provider"`
	Locale   string `json:"locale"`
}

type CheckoutResponseDTO struct {
	OrderID     string `json:"orderId"`
	Provider    string `json:"provider"`
	CheckoutURL string `json:"checkoutUrl"`
}

type ClickFormDTO struct {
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

type ClickResponseDTO struct {
	ClickTransID      *int64 `json:"click_trans_id"`
	MerchantTransID   string `json:"merchant_trans_id"`
	MerchantPrepareID string `json:"merchant_prepare_id,omitempty"`
	MerchantConfirmID string `json:"merchant_confirm_id,omitempty"`
	Error             int32  `json:"error"`
	ErrorNote         string `json:"error_note"`
}

type LedgerBalanceDTO struct {
	Account string `json:"account"`
	Balance int64  `json:"balance"`
}

type LedgerIntegrityDTO struct {
	Balanced bool `json:"balanced"`
}

func toPaymentDTO(p *paymentv1.Payment) *PaymentDTO {
	return &PaymentDTO{
		ID:                p.GetId(),
		OrderID:           p.GetOrderId(),
		Amount:            p.GetAmount(),
		Currency:          p.GetCurrency(),
		Status:            p.GetStatus().String(),
		Provider:          p.GetProvider().String(),
		ProviderReference: p.GetProviderReference(),
		FailureReason:     p.GetFailureReason(),
		CreatedAt:         p.GetCreatedAt().AsTime(),
		UpdatedAt:         p.GetUpdatedAt().AsTime(),
	}
}
