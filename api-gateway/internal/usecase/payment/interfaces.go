package payment

import (
	"context"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
)

type Client interface {
	GetPaymentByOrderID(ctx context.Context, req *paymentv1.GetPaymentByOrderIDRequest) (*paymentv1.GetPaymentByOrderIDResponse, error)
	GetLedgerBalance(ctx context.Context, req *paymentv1.GetLedgerBalanceRequest) (*paymentv1.GetLedgerBalanceResponse, error)
	CheckLedgerIntegrity(ctx context.Context, req *paymentv1.CheckLedgerIntegrityRequest) (*paymentv1.CheckLedgerIntegrityResponse, error)
}

type UseCase interface {
	GetByOrderID(ctx context.Context, orderID string) (*PaymentDTO, error)
	GetLedgerBalance(ctx context.Context, account paymentv1.LedgerAccount) (*LedgerBalanceDTO, error)
	CheckLedgerIntegrity(ctx context.Context) (*LedgerIntegrityDTO, error)
}
