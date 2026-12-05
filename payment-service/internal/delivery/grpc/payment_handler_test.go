package grpc

import (
	"context"
	"testing"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/payment"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type stubPaymentSvc struct{}

func (s *stubPaymentSvc) ProcessChargeCommand(context.Context, payment.ChargeCommand) (*domain.Payment, error) {
	return nil, nil
}
func (s *stubPaymentSvc) ProcessRefundCommand(context.Context, payment.RefundCommand) (*domain.Payment, error) {
	return nil, nil
}
func (s *stubPaymentSvc) GetByOrderID(_ context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	return &domain.Payment{ID: uuid.New(), OrderID: orderID, Amount: 1000, Currency: "USD", Status: domain.PaymentStatusCompleted}, nil
}

type stubLedgerSvc struct{}

func (s *stubLedgerSvc) GetBalance(_ context.Context, _ domain.LedgerAccount) (int64, error) {
	return 1000, nil
}
func (s *stubLedgerSvc) IsBalanced(context.Context) (bool, error) {
	return true, nil
}

func TestPaymentGRPCServer(t *testing.T) {
	h := NewPaymentGRPCServer(&stubPaymentSvc{}, &stubLedgerSvc{}, nil)
	ctx := context.Background()

	_, err := h.GetPaymentByOrderID(ctx, &paymentv1.GetPaymentByOrderIDRequest{OrderId: "bad"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", status.Code(err))
	}

	p, err := h.GetPaymentByOrderID(ctx, &paymentv1.GetPaymentByOrderIDRequest{OrderId: uuid.NewString()})
	if err != nil || p.GetPayment().GetStatus() != paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED {
		t.Fatalf("unexpected GetPaymentByOrderID: resp=%v err=%v", p, err)
	}

	bal, err := h.GetLedgerBalance(ctx, &paymentv1.GetLedgerBalanceRequest{Account: paymentv1.LedgerAccount_LEDGER_ACCOUNT_GATEWAY_CLEARING})
	if err != nil || bal.GetBalance() != 1000 {
		t.Fatalf("unexpected GetLedgerBalance: resp=%v err=%v", bal, err)
	}

	integrity, err := h.CheckLedgerIntegrity(ctx, &paymentv1.CheckLedgerIntegrityRequest{})
	if err != nil || !integrity.GetBalanced() {
		t.Fatalf("unexpected CheckLedgerIntegrity: resp=%v err=%v", integrity, err)
	}
}
