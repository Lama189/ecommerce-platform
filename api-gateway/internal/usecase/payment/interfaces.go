package payment

import (
	"context"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
)

type Client interface {
	GetPaymentByOrderID(ctx context.Context, req *paymentv1.GetPaymentByOrderIDRequest) (*paymentv1.GetPaymentByOrderIDResponse, error)
	GetLedgerBalance(ctx context.Context, req *paymentv1.GetLedgerBalanceRequest) (*paymentv1.GetLedgerBalanceResponse, error)
	CheckLedgerIntegrity(ctx context.Context, req *paymentv1.CheckLedgerIntegrityRequest) (*paymentv1.CheckLedgerIntegrityResponse, error)
	CreateCheckoutLink(ctx context.Context, req *paymentv1.CreateCheckoutLinkRequest) (*paymentv1.CreateCheckoutLinkResponse, error)
	HandlePaymeRPC(ctx context.Context, req *paymentv1.HandlePaymeRPCRequest) (*paymentv1.HandlePaymeRPCResponse, error)
	HandleClickPrepare(ctx context.Context, req *paymentv1.HandleClickPrepareRequest) (*paymentv1.HandleClickPrepareResponse, error)
	HandleClickComplete(ctx context.Context, req *paymentv1.HandleClickCompleteRequest) (*paymentv1.HandleClickCompleteResponse, error)
}

type UseCase interface {
	GetByOrderID(ctx context.Context, orderID string) (*PaymentDTO, error)
	GetLedgerBalance(ctx context.Context, account paymentv1.LedgerAccount) (*LedgerBalanceDTO, error)
	CheckLedgerIntegrity(ctx context.Context) (*LedgerIntegrityDTO, error)
	CreateCheckoutLink(ctx context.Context, userID int64, req CheckoutRequestDTO) (*CheckoutResponseDTO, error)
	HandlePaymeRPC(ctx context.Context, authHeader string, rawBody []byte) ([]byte, error)
	HandleClickPrepare(ctx context.Context, req ClickFormDTO) (*ClickResponseDTO, error)
	HandleClickComplete(ctx context.Context, req ClickFormDTO) (*ClickResponseDTO, error)
}
