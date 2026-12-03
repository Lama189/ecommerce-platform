package payment

import (
	"context"
	"time"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
)

type Client interface {
	GetPaymentByOrderID(ctx context.Context, req *paymentv1.GetPaymentByOrderIDRequest) (*paymentv1.Payment, error)
	GetLedgerBalance(ctx context.Context, req *paymentv1.GetLedgerBalanceRequest) (*paymentv1.LedgerBalanceResponse, error)
	CheckLedgerIntegrity(ctx context.Context, req *paymentv1.CheckLedgerIntegrityRequest) (*paymentv1.LedgerIntegrityResponse, error)
}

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

type UseCase interface {
	GetByOrderID(ctx context.Context, orderID string) (*PaymentDTO, error)
	GetLedgerBalance(ctx context.Context, account paymentv1.LedgerAccount) (*LedgerBalanceDTO, error)
	CheckLedgerIntegrity(ctx context.Context) (*LedgerIntegrityDTO, error)
}

type useCase struct {
	client Client
}

func NewUseCase(client Client) UseCase {
	return &useCase{client: client}
}

func (u *useCase) GetByOrderID(ctx context.Context, orderID string) (*PaymentDTO, error) {
	p, err := u.client.GetPaymentByOrderID(ctx, &paymentv1.GetPaymentByOrderIDRequest{OrderId: orderID})
	if err != nil {
		return nil, err
	}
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
	}, nil
}

func (u *useCase) GetLedgerBalance(ctx context.Context, account paymentv1.LedgerAccount) (*LedgerBalanceDTO, error) {
	resp, err := u.client.GetLedgerBalance(ctx, &paymentv1.GetLedgerBalanceRequest{Account: account})
	if err != nil {
		return nil, err
	}
	return &LedgerBalanceDTO{
		Account: resp.GetAccount().String(),
		Balance: resp.GetBalance(),
	}, nil
}

func (u *useCase) CheckLedgerIntegrity(ctx context.Context) (*LedgerIntegrityDTO, error) {
	resp, err := u.client.CheckLedgerIntegrity(ctx, &paymentv1.CheckLedgerIntegrityRequest{})
	if err != nil {
		return nil, err
	}
	return &LedgerIntegrityDTO{
		Balanced: resp.GetBalanced(),
	}, nil
}
