package payment

import (
	"context"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
)

type useCase struct {
	client Client
}

func NewUseCase(client Client) UseCase {
	return &useCase{client: client}
}

func (u *useCase) GetByOrderID(ctx context.Context, orderID string) (*PaymentDTO, error) {
	resp, err := u.client.GetPaymentByOrderID(ctx, &paymentv1.GetPaymentByOrderIDRequest{OrderId: orderID})
	if err != nil {
		return nil, err
	}
	return toPaymentDTO(resp.GetPayment()), nil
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
