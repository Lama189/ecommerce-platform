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
	ProviderReference string    `json:"providerReference,omitempty"`
	FailureReason     string    `json:"failureReason,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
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
		ProviderReference: p.GetProviderReference(),
		FailureReason:     p.GetFailureReason(),
		CreatedAt:         p.GetCreatedAt().AsTime(),
		UpdatedAt:         p.GetUpdatedAt().AsTime(),
	}
}
