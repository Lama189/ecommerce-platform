package grpc

import (
	"context"
	"encoding/json"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/ledger"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/payment"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/provider"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type PaymentGRPCServer struct {
	paymentv1.UnimplementedPaymentServiceServer
	payments  payment.Service
	ledger    ledger.Service
	providers provider.Service
}

func NewPaymentGRPCServer(payments payment.Service, ledgerSvc ledger.Service, providers provider.Service) *PaymentGRPCServer {
	return &PaymentGRPCServer{
		payments:  payments,
		ledger:    ledgerSvc,
		providers: providers,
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

func (s *PaymentGRPCServer) CreateCheckoutLink(ctx context.Context, req *paymentv1.CreateCheckoutLinkRequest) (*paymentv1.CreateCheckoutLinkResponse, error) {
	if s.providers == nil {
		return nil, status.Error(codes.Unimplemented, "provider service not configured")
	}
	orderID, err := uuid.Parse(req.GetOrderId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	res, err := s.providers.GenerateCheckoutLink(ctx, provider.CheckoutRequestDTO{
		OrderID:  orderID,
		UserID:   req.GetUserId(),
		Provider: fromProtoProvider(req.GetProvider()),
		Locale:   req.GetLocale(),
	})
	if err != nil {
		return nil, mapDomainError(err)
	}
	return &paymentv1.CreateCheckoutLinkResponse{
		OrderId:     res.OrderID.String(),
		Provider:    toProtoProvider(res.Provider),
		CheckoutUrl: res.CheckoutURL,
	}, nil
}

func (s *PaymentGRPCServer) HandlePaymeRPC(ctx context.Context, req *paymentv1.HandlePaymeRPCRequest) (*paymentv1.HandlePaymeRPCResponse, error) {
	if s.providers == nil {
		return nil, status.Error(codes.Unimplemented, "provider service not configured")
	}
	resp := s.providers.HandlePaymeRPC(ctx, req.GetAuthorization(), req.GetRawBody())
	raw, err := json.Marshal(resp)
	if err != nil {
		return nil, status.Error(codes.Internal, "marshal payme response")
	}
	return &paymentv1.HandlePaymeRPCResponse{RawBody: raw}, nil
}

func (s *PaymentGRPCServer) HandleClickPrepare(ctx context.Context, req *paymentv1.HandleClickPrepareRequest) (*paymentv1.HandleClickPrepareResponse, error) {
	if s.providers == nil {
		return nil, status.Error(codes.Unimplemented, "provider service not configured")
	}
	res := s.providers.HandleClickPrepare(ctx, provider.ClickFormRequest{
		ClickTransID:      req.GetClickTransId(),
		ServiceID:         req.GetServiceId(),
		ClickPaydocID:     req.GetClickPaydocId(),
		MerchantTransID:   req.GetMerchantTransId(),
		MerchantPrepareID: req.GetMerchantPrepareId(),
		Amount:            req.GetAmount(),
		Action:            req.GetAction(),
		Error:             req.GetError(),
		ErrorNote:         req.GetErrorNote(),
		SignTime:          req.GetSignTime(),
		SignString:        req.GetSignString(),
	})
	return &paymentv1.HandleClickPrepareResponse{
		ClickTransId:      res.ClickTransID,
		MerchantTransId:   res.MerchantTransID,
		MerchantPrepareId: res.MerchantPrepareID,
		MerchantConfirmId: res.MerchantConfirmID,
		Error:             int32(res.Error),
		ErrorNote:         res.ErrorNote,
	}, nil
}

func (s *PaymentGRPCServer) HandleClickComplete(ctx context.Context, req *paymentv1.HandleClickCompleteRequest) (*paymentv1.HandleClickCompleteResponse, error) {
	if s.providers == nil {
		return nil, status.Error(codes.Unimplemented, "provider service not configured")
	}
	res := s.providers.HandleClickComplete(ctx, provider.ClickFormRequest{
		ClickTransID:      req.GetClickTransId(),
		ServiceID:         req.GetServiceId(),
		ClickPaydocID:     req.GetClickPaydocId(),
		MerchantTransID:   req.GetMerchantTransId(),
		MerchantPrepareID: req.GetMerchantPrepareId(),
		Amount:            req.GetAmount(),
		Action:            req.GetAction(),
		Error:             req.GetError(),
		ErrorNote:         req.GetErrorNote(),
		SignTime:          req.GetSignTime(),
		SignString:        req.GetSignString(),
	})
	return &paymentv1.HandleClickCompleteResponse{
		ClickTransId:      res.ClickTransID,
		MerchantTransId:   res.MerchantTransID,
		MerchantPrepareId: res.MerchantPrepareID,
		MerchantConfirmId: res.MerchantConfirmID,
		Error:             int32(res.Error),
		ErrorNote:         res.ErrorNote,
	}, nil
}

func toProtoPayment(p *domain.Payment) *paymentv1.Payment {
	return &paymentv1.Payment{
		Id:                p.ID.String(),
		OrderId:           p.OrderID.String(),
		Amount:            p.Amount,
		Currency:          p.Currency,
		Status:            toProtoPaymentStatus(p.Status),
		Provider:          toProtoProvider(p.Provider),
		ProviderReference: p.ProviderReference,
		FailureReason:     p.FailureReason,
		CreatedAt:         timestamppb.New(p.CreatedAt),
		UpdatedAt:         timestamppb.New(p.UpdatedAt),
	}
}

func fromProtoProvider(p paymentv1.PaymentProvider) domain.PaymentProvider {
	switch p {
	case paymentv1.PaymentProvider_PAYMENT_PROVIDER_PAYME:
		return domain.PaymentProviderPayme
	case paymentv1.PaymentProvider_PAYMENT_PROVIDER_CLICK:
		return domain.PaymentProviderClick
	default:
		return ""
	}
}

func toProtoProvider(p domain.PaymentProvider) paymentv1.PaymentProvider {
	switch p {
	case domain.PaymentProviderPayme:
		return paymentv1.PaymentProvider_PAYMENT_PROVIDER_PAYME
	case domain.PaymentProviderClick:
		return paymentv1.PaymentProvider_PAYMENT_PROVIDER_CLICK
	default:
		return paymentv1.PaymentProvider_PAYMENT_PROVIDER_UNSPECIFIED
	}
}

func toProtoPaymentStatus(s domain.PaymentStatus) paymentv1.PaymentStatus {
	switch s {
	case domain.PaymentStatusPending:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_PENDING
	case domain.PaymentStatusCompleted:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_COMPLETED
	case domain.PaymentStatusFailed:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_FAILED
	case domain.PaymentStatusRefunded:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_REFUNDED
	case domain.PaymentStatusCancelled:
		return paymentv1.PaymentStatus_PAYMENT_STATUS_CANCELLED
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
