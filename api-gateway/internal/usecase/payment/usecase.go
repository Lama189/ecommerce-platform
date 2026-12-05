package payment

import (
	"context"
	"strings"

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

func (u *useCase) CreateCheckoutLink(ctx context.Context, userID int64, req CheckoutRequestDTO) (*CheckoutResponseDTO, error) {
	resp, err := u.client.CreateCheckoutLink(ctx, &paymentv1.CreateCheckoutLinkRequest{
		OrderId:  req.OrderID,
		UserId:   userID,
		Provider: parseProvider(req.Provider),
		Locale:   req.Locale,
	})
	if err != nil {
		return nil, err
	}
	return &CheckoutResponseDTO{
		OrderID:     resp.GetOrderId(),
		Provider:    strings.ToLower(strings.TrimPrefix(resp.GetProvider().String(), "PAYMENT_PROVIDER_")),
		CheckoutURL: resp.GetCheckoutUrl(),
	}, nil
}

func (u *useCase) HandlePaymeRPC(ctx context.Context, authHeader string, rawBody []byte) ([]byte, error) {
	resp, err := u.client.HandlePaymeRPC(ctx, &paymentv1.HandlePaymeRPCRequest{
		Authorization: authHeader,
		RawBody:       rawBody,
	})
	if err != nil {
		return nil, err
	}
	return resp.GetRawBody(), nil
}

func (u *useCase) HandleClickPrepare(ctx context.Context, req ClickFormDTO) (*ClickResponseDTO, error) {
	resp, err := u.client.HandleClickPrepare(ctx, &paymentv1.HandleClickPrepareRequest{
		ClickTransId:      req.ClickTransID,
		ServiceId:         req.ServiceID,
		ClickPaydocId:     req.ClickPaydocID,
		MerchantTransId:   req.MerchantTransID,
		MerchantPrepareId: req.MerchantPrepareID,
		Amount:            req.Amount,
		Action:            req.Action,
		Error:             req.Error,
		ErrorNote:         req.ErrorNote,
		SignTime:          req.SignTime,
		SignString:        req.SignString,
	})
	if err != nil {
		return nil, err
	}
	return &ClickResponseDTO{
		ClickTransID:      resp.ClickTransId,
		MerchantTransID:   resp.GetMerchantTransId(),
		MerchantPrepareID: resp.GetMerchantPrepareId(),
		MerchantConfirmID: resp.GetMerchantConfirmId(),
		Error:             resp.GetError(),
		ErrorNote:         resp.GetErrorNote(),
	}, nil
}

func (u *useCase) HandleClickComplete(ctx context.Context, req ClickFormDTO) (*ClickResponseDTO, error) {
	resp, err := u.client.HandleClickComplete(ctx, &paymentv1.HandleClickCompleteRequest{
		ClickTransId:      req.ClickTransID,
		ServiceId:         req.ServiceID,
		ClickPaydocId:     req.ClickPaydocID,
		MerchantTransId:   req.MerchantTransID,
		MerchantPrepareId: req.MerchantPrepareID,
		Amount:            req.Amount,
		Action:            req.Action,
		Error:             req.Error,
		ErrorNote:         req.ErrorNote,
		SignTime:          req.SignTime,
		SignString:        req.SignString,
	})
	if err != nil {
		return nil, err
	}
	return &ClickResponseDTO{
		ClickTransID:      resp.ClickTransId,
		MerchantTransID:   resp.GetMerchantTransId(),
		MerchantPrepareID: resp.GetMerchantPrepareId(),
		MerchantConfirmID: resp.GetMerchantConfirmId(),
		Error:             resp.GetError(),
		ErrorNote:         resp.GetErrorNote(),
	}, nil
}

func parseProvider(raw string) paymentv1.PaymentProvider {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "payme":
		return paymentv1.PaymentProvider_PAYMENT_PROVIDER_PAYME
	case "click":
		return paymentv1.PaymentProvider_PAYMENT_PROVIDER_CLICK
	default:
		return paymentv1.PaymentProvider_PAYMENT_PROVIDER_UNSPECIFIED
	}
}
