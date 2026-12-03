package grpc

import (
	"context"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/ledger"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/payment"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentGRPCServer struct {
	paymentv1.UnimplementedPaymentServiceServer
	payments payment.Service
	ledger   ledger.Service
}

func NewPaymentGRPCServer(payments payment.Service, ledgerSvc ledger.Service) *PaymentGRPCServer {
	return &PaymentGRPCServer{
		payments: payments,
		ledger:   ledgerSvc,
	}
}

func (s *PaymentGRPCServer) GetPaymentByOrderID(ctx context.Context, req *paymentv1.GetPaymentByOrderIDRequest) (*paymentv1.GetPaymentByOrderIDResponse, error) {
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}

	p, err := s.payments.GetByOrderID(ctx, orderID)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &paymentv1.GetPaymentByOrderIDResponse{Payment: toProtoPayment(p)}, nil
}

func (s *PaymentGRPCServer) GetLedgerBalance(ctx context.Context, req *paymentv1.GetLedgerBalanceRequest) (*paymentv1.GetLedgerBalanceResponse, error) {
	account, err := toDomainAccount(req.GetAccount())
	if err != nil {
		return nil, mapDomainError(err)
	}

	balance, err := s.ledger.GetBalance(ctx, account)
	if err != nil {
		return nil, mapDomainError(err)
	}

	return &paymentv1.GetLedgerBalanceResponse{
		Account: req.GetAccount(),
		Balance: balance,
	}, nil
}

func (s *PaymentGRPCServer) CheckLedgerIntegrity(ctx context.Context, _ *paymentv1.CheckLedgerIntegrityRequest) (*paymentv1.CheckLedgerIntegrityResponse, error) {
	balanced, err := s.ledger.IsBalanced(ctx)
	if err != nil {
		return nil, mapDomainError(err)
	}
	return &paymentv1.CheckLedgerIntegrityResponse{
		Balanced: balanced,
	}, nil
}

func toProtoPayment(p *domain.Payment) *paymentv1.Payment {
	return &paymentv1.Payment{
		Id:                p.ID.String(),
		OrderId:           p.OrderID.String(),
		Amount:            p.Amount,
		Currency:          p.Currency,
		Status:            toProtoPaymentStatus(p.Status),
		ProviderReference: p.ProviderReference,
		FailureReason:     p.FailureReason,
		CreatedAt:         timestamppb.New(p.CreatedAt),
		UpdatedAt:         timestamppb.New(p.UpdatedAt),
	}
}

func toProtoPaymentStatus(s domain.PaymentStatus) paymentv1.PaymentStatus {
	switch s {
	case domain.PaymentStatusCompleted:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED
	case domain.PaymentStatusFailed:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_FAILED
	case domain.PaymentStatusRefunded:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_REFUNDED
	default:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED
	}
}

func toDomainAccount(a paymentv1.LedgerAccount) (domain.LedgerAccount, error) {
	switch a {
	case paymentv1.LedgerAccount_LEDGER_ACCOUNT_GATEWAY_CLEARING:
		return domain.LedgerAccountGatewayClearing, nil
	case paymentv1.LedgerAccount_LEDGER_ACCOUNT_MERCHANT_REVENUE:
		return domain.LedgerAccountMerchantRevenue, nil
	default:
		return "", domain.ErrInvalidLedgerAccount
	}
}
