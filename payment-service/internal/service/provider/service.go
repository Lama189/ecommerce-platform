package provider

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/config"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/infrastructure/fiscal"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/uow"
	"github.com/google/uuid"
)

type Service interface {
	GenerateCheckoutLink(ctx context.Context, req CheckoutRequestDTO) (*CheckoutResponseDTO, error)
	HandlePaymeRPC(ctx context.Context, authHeader string, rawBody []byte) PaymeRPCResponse
	HandleClickPrepare(ctx context.Context, req ClickFormRequest) ClickResponse
	HandleClickComplete(ctx context.Context, req ClickFormRequest) ClickResponse
}

type service struct {
	uowManager  uow.Manager
	orders      grpcclient.OrderReader
	paymeCfg    config.PaymeConfig
	clickCfg    config.ClickConfig
	fiscalCfg   config.FiscalConfig
	clickFiscal *fiscal.ClickFiscalClient
	logger      *slog.Logger
}

func NewService(
	uowManager uow.Manager,
	orders grpcclient.OrderReader,
	paymeCfg config.PaymeConfig,
	clickCfg config.ClickConfig,
	fiscalCfg config.FiscalConfig,
	clickFiscal *fiscal.ClickFiscalClient,
	logger *slog.Logger,
) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		uowManager:  uowManager,
		orders:      orders,
		paymeCfg:    paymeCfg,
		clickCfg:    clickCfg,
		fiscalCfg:   fiscalCfg,
		clickFiscal: clickFiscal,
		logger:      logger,
	}
}

func (s *service) GenerateCheckoutLink(ctx context.Context, req CheckoutRequestDTO) (*CheckoutResponseDTO, error) {
	order, err := s.orders.GetOrderForPayment(ctx, req.OrderID)
	if err != nil {
		return nil, err
	}
	if order == nil || (req.UserID > 0 && order.UserID != req.UserID) {
		return nil, domain.ErrNotFound
	}
	if !order.IsOnlinePayment() {
		return nil, fmt.Errorf("%w: order payment_method is '%s'", domain.ErrOrderNotPayable, order.PaymentMethod)
	}
	if order.IsPaid() {
		return nil, fmt.Errorf("%w: order is already paid", domain.ErrOrderNotPayable)
	}
	if order.IsCancelled() {
		return nil, fmt.Errorf("%w: cannot pay for cancelled order", domain.ErrOrderNotPayable)
	}

	var checkoutURL string
	switch req.Provider {
	case domain.PaymentProviderPayme:
		if s.paymeCfg.MerchantID == "" || s.paymeCfg.Key == "" {
			return nil, fmt.Errorf("%w: payme", domain.ErrProviderNotConfig)
		}
		lang := req.Locale
		if lang != "ru" && lang != "uz" && lang != "en" {
			lang = "uz"
		}
		parts := []string{
			fmt.Sprintf("m=%s", s.paymeCfg.MerchantID),
			fmt.Sprintf("ac.%s=%s", s.accountField(), order.ID.String()),
			fmt.Sprintf("a=%d", order.TotalAmount),
			fmt.Sprintf("l=%s", lang),
		}
		if s.paymeCfg.ReturnURL != "" {
			parts = append(parts, fmt.Sprintf("c=%s", s.paymeCfg.ReturnURL))
		}
		encoded := base64.StdEncoding.EncodeToString([]byte(strings.Join(parts, ";")))
		checkoutURL = fmt.Sprintf("%s/%s", strings.TrimRight(s.paymeCfg.CheckoutURL, "/"), encoded)

	case domain.PaymentProviderClick:
		if s.clickCfg.ServiceID == "" || s.clickCfg.MerchantID == "" || s.clickCfg.SecretKey == "" {
			return nil, fmt.Errorf("%w: click", domain.ErrProviderNotConfig)
		}
		q := url.Values{}
		q.Set("service_id", s.clickCfg.ServiceID)
		q.Set("merchant_id", s.clickCfg.MerchantID)
		q.Set("amount", formatTiyinAsSum(order.TotalAmount))
		q.Set("transaction_param", order.ID.String())
		if s.clickCfg.ReturnURL != "" {
			q.Set("return_url", s.clickCfg.ReturnURL)
		}
		checkoutURL = fmt.Sprintf("%s?%s", s.clickCfg.PayURL, q.Encode())

	default:
		return nil, fmt.Errorf("%w: unsupported payment provider '%s'", domain.ErrInvalidInput, req.Provider)
	}

	return &CheckoutResponseDTO{
		OrderID:     order.ID,
		Provider:    req.Provider,
		CheckoutURL: checkoutURL,
	}, nil
}

func (s *service) HandlePaymeRPC(ctx context.Context, authHeader string, rawBody []byte) PaymeRPCResponse {
	if !s.verifyPaymeAuth(ctx, authHeader) {
		return PaymeRPCResponse{
			Error: &PaymeRPCError{
				Code:    domain.PaymeErrNoAccess,
				Message: paymeErrorMessage(domain.PaymeErrNoAccess),
			},
		}
	}

	var req PaymeRPCRequest
	if err := json.Unmarshal(rawBody, &req); err != nil {
		return PaymeRPCResponse{
			Error: &PaymeRPCError{
				Code:    domain.PaymeErrParseError,
				Message: paymeErrorMessage(domain.PaymeErrParseError),
			},
		}
	}

	var res any
	var err error
	switch req.Method {
	case "CheckPerformTransaction":
		res, err = s.paymeCheckPerform(ctx, req.Params)
	case "CreateTransaction":
		res, err = s.paymeCreate(ctx, req.Params)
	case "PerformTransaction":
		res, err = s.paymePerform(ctx, req.Params)
	case "CancelTransaction":
		res, err = s.paymeCancel(ctx, req.Params)
	case "CheckTransaction":
		res, err = s.paymeCheck(ctx, req.Params)
	case "GetStatement":
		res, err = s.paymeGetStatement(ctx, req.Params)
	case "SetFiscalData":
		res, err = s.paymeSetFiscalData(ctx, req.Params)
	case "ChangePassword":
		res, err = s.paymeChangePassword(ctx, req.Params)
	default:
		err = &domain.PaymeError{Code: domain.PaymeErrNoSuchMethod}
	}

	if err != nil {
		var pErr *domain.PaymeError
		if !errors.As(err, &pErr) {
			s.logger.ErrorContext(ctx, "unexpected payme error", slog.String("method", req.Method), slog.Any("error", err))
			pErr = &domain.PaymeError{Code: domain.PaymeErrSystemError}
		}
		return PaymeRPCResponse{
			ID: req.ID,
			Error: &PaymeRPCError{
				Code:    pErr.Code,
				Message: paymeErrorMessage(pErr.Code),
				Data:    pErr.Data,
			},
		}
	}

	return PaymeRPCResponse{
		ID:     req.ID,
		Result: res,
	}
}

func (s *service) verifyPaymeAuth(ctx context.Context, authHeader string) bool {
	if !strings.HasPrefix(authHeader, "Basic ") {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(authHeader[6:]))
	if err != nil {
		return false
	}
	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return false
	}
	providedKey := parts[1]

	expectedKey := s.paymeCfg.Key
	_ = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		k, err := u.Transactions().GetPaymeKey(ctx)
		if err != nil || k == nil {
			return err
		}
		if hmac.Equal([]byte(k.EnvFingerprint), []byte(sha256Hex(s.paymeCfg.Key))) {
			expectedKey = k.KeyValue
		}
		return nil
	})

	if expectedKey == "" {
		return false
	}
	return hmac.Equal([]byte(providedKey), []byte(expectedKey))
}

func (s *service) paymeCheckPerform(ctx context.Context, params map[string]any) (map[string]any, error) {
	amount, err := parsePaymeAmount(params)
	if err != nil {
		return nil, err
	}
	orderID, err := s.parsePaymeOrderID(params)
	if err != nil {
		return nil, err
	}
	o, err := s.orders.GetOrderForPayment(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if err := s.validatePayableOrder(o, amount); err != nil {
		return nil, err
	}

	var busy bool
	err = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		var err error
		busy, err = u.Transactions().HasActiveTransaction(ctx, o.ID, domain.PaymentProviderPayme, nowMs()-domain.PaymeTimeoutMs)
		return err
	})
	if err != nil {
		return nil, err
	}
	if busy {
		return nil, &domain.PaymeError{Code: domain.PaymeErrOrderBusy, Data: s.accountField()}
	}

	items := make([]map[string]any, 0, len(o.Items))
	for _, it := range o.Items {
		ikpu := s.fiscalCfg.DefaultIKPU
		if it.IKPU != "" {
			ikpu = it.IKPU
		}
		pkg := s.fiscalCfg.PackageCode
		if it.PackageCode != "" {
			pkg = it.PackageCode
		}
		vat := s.fiscalCfg.VATPercent
		if it.VATPercent > 0 {
			vat = int(it.VATPercent)
		}
		title := it.ProductName
		if title == "" {
			title = "Товар"
		}
		items = append(items, map[string]any{
			"title":        title,
			"price":        it.UnitPrice,
			"count":        it.Quantity,
			"code":         ikpu,
			"package_code": pkg,
			"vat_percent":  vat,
		})
	}
	return map[string]any{
		"allow":  true,
		"detail": map[string]any{"receipt_type": 0, "items": items},
	}, nil
}

func (s *service) paymeCreate(ctx context.Context, params map[string]any) (map[string]any, error) {
	paymeID, _ := params["id"].(string)
	if paymeID == "" {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}
	amount, err := parsePaymeAmount(params)
	if err != nil {
		return nil, err
	}
	orderID, err := s.parsePaymeOrderID(params)
	if err != nil {
		return nil, err
	}

	o, err := s.orders.GetOrderForPayment(ctx, orderID)
	if err != nil {
		return nil, err
	}

	var result map[string]any
	var expired bool

	err = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		existing, err := u.Transactions().GetByProviderExternalIDForUpdate(ctx, domain.PaymentProviderPayme, paymeID)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.IsPaymeExpired(nowMs()) {
				existing.MarkPaymeCancelled(4, nowMs())
				if err := u.Transactions().Update(ctx, existing); err != nil {
					return err
				}
				expired = true
				return nil
			}
			if existing.State != domain.PaymeStateCreated {
				return &domain.PaymeError{Code: domain.PaymeErrCannotPerform}
			}
			result = map[string]any{
				"create_time": existing.CreateTimeMs,
				"transaction": existing.ID.String(),
				"state":       existing.State,
			}
			return nil
		}

		if err := s.validatePayableOrder(o, amount); err != nil {
			return err
		}
		busy, err := u.Transactions().HasActiveTransaction(ctx, o.ID, domain.PaymentProviderPayme, nowMs()-domain.PaymeTimeoutMs)
		if err != nil {
			return err
		}
		if busy {
			return &domain.PaymeError{Code: domain.PaymeErrOrderBusy, Data: s.accountField()}
		}

		tx := domain.NewPaymentTransaction(o.ID, domain.PaymentProviderPayme, paymeID, amount, domain.PaymeStateCreated, nowMs())
		if acc, ok := params["account"].(map[string]any); ok {
			tx.RawAccount = acc
		}
		if err := u.Transactions().Add(ctx, tx); err != nil {
			return &domain.PaymeError{Code: domain.PaymeErrCannotPerform}
		}
		result = map[string]any{
			"create_time": tx.CreateTimeMs,
			"transaction": tx.ID.String(),
			"state":       tx.State,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if expired {
		return nil, &domain.PaymeError{Code: domain.PaymeErrCannotPerform}
	}
	return result, nil
}

func (s *service) paymePerform(ctx context.Context, params map[string]any) (map[string]any, error) {
	paymeID, _ := params["id"].(string)
	if paymeID == "" {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}

	var result map[string]any
	var expired bool

	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		tx, err := u.Transactions().GetByProviderExternalIDForUpdate(ctx, domain.PaymentProviderPayme, paymeID)
		if err != nil {
			return err
		}
		if tx == nil {
			return &domain.PaymeError{Code: domain.PaymeErrNotFound}
		}
		if tx.IsPaymeExpired(nowMs()) {
			tx.MarkPaymeCancelled(4, nowMs())
			if err := u.Transactions().Update(ctx, tx); err != nil {
				return err
			}
			expired = true
			return nil
		}
		if tx.State == domain.PaymeStatePerformed {
			result = map[string]any{
				"transaction":  tx.ID.String(),
				"perform_time": tx.PerformTimeMs,
				"state":        tx.State,
			}
			return nil
		}
		if tx.State != domain.PaymeStateCreated {
			return &domain.PaymeError{Code: domain.PaymeErrCannotPerform}
		}

		o, err := s.orders.GetOrderForPayment(ctx, tx.OrderID)
		if err != nil {
			return err
		}
		if o == nil || o.IsPaid() || o.IsCancelled() {
			return &domain.PaymeError{Code: domain.PaymeErrCannotPerform}
		}

		tx.MarkPaymePerformed(nowMs())
		if err := u.Transactions().Update(ctx, tx); err != nil {
			return err
		}

		ref := "Payme " + tx.ExternalID
		if err := s.recordCompletedPayment(ctx, u, o, domain.PaymentProviderPayme, ref, tx.AmountTiyin); err != nil {
			return err
		}

		result = map[string]any{
			"transaction":  tx.ID.String(),
			"perform_time": tx.PerformTimeMs,
			"state":        tx.State,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if expired {
		return nil, &domain.PaymeError{Code: domain.PaymeErrCannotPerform}
	}
	return result, nil
}

func (s *service) paymeCancel(ctx context.Context, params map[string]any) (map[string]any, error) {
	paymeID, _ := params["id"].(string)
	reasonFloat, ok := params["reason"].(float64)
	if paymeID == "" || !ok {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}
	reason := int(reasonFloat)

	var result map[string]any
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		tx, err := u.Transactions().GetByProviderExternalIDForUpdate(ctx, domain.PaymentProviderPayme, paymeID)
		if err != nil {
			return err
		}
		if tx == nil {
			return &domain.PaymeError{Code: domain.PaymeErrNotFound}
		}
		if tx.State == domain.PaymeStateCancelled || tx.State == domain.PaymeStateCancelPaid {
			result = map[string]any{
				"transaction": tx.ID.String(),
				"cancel_time": tx.CancelTimeMs,
				"state":       tx.State,
			}
			return nil
		}
		if tx.State == domain.PaymeStatePerformed {
			o, err := s.orders.GetOrderForPayment(ctx, tx.OrderID)
			if err != nil {
				return err
			}
			if o != nil && o.IsDeliveredOrConfirmed() {
				return &domain.PaymeError{Code: domain.PaymeErrCannotCancel}
			}
			if err := s.recordRefundedPayment(ctx, u, tx.OrderID, fmt.Sprintf("payme cancel reason %d", reason)); err != nil {
				return err
			}
		}
		tx.MarkPaymeCancelled(reason, nowMs())
		if err := u.Transactions().Update(ctx, tx); err != nil {
			return err
		}
		result = map[string]any{
			"transaction": tx.ID.String(),
			"cancel_time": tx.CancelTimeMs,
			"state":       tx.State,
		}
		return nil
	})
	return result, err
}

func (s *service) paymeCheck(ctx context.Context, params map[string]any) (map[string]any, error) {
	paymeID, _ := params["id"].(string)
	if paymeID == "" {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}
	var result map[string]any
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		tx, err := u.Transactions().GetByProviderExternalID(ctx, domain.PaymentProviderPayme, paymeID)
		if err != nil {
			return err
		}
		if tx == nil {
			return &domain.PaymeError{Code: domain.PaymeErrNotFound}
		}
		var reason any
		if tx.CancelReason != nil {
			reason = *tx.CancelReason
		}
		result = map[string]any{
			"create_time":  tx.CreateTimeMs,
			"perform_time": tx.PerformTimeMs,
			"cancel_time":  tx.CancelTimeMs,
			"transaction":  tx.ID.String(),
			"state":        tx.State,
			"reason":       reason,
		}
		return nil
	})
	return result, err
}

func (s *service) paymeGetStatement(ctx context.Context, params map[string]any) (map[string]any, error) {
	fromF, ok1 := params["from"].(float64)
	toF, ok2 := params["to"].(float64)
	if !ok1 || !ok2 {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}
	var txs []map[string]any
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		list, err := u.Transactions().ListPaymeByPeriod(ctx, int64(fromF), int64(toF))
		if err != nil {
			return err
		}
		txs = make([]map[string]any, 0, len(list))
		for _, tx := range list {
			var reason any
			if tx.CancelReason != nil {
				reason = *tx.CancelReason
			}
			txs = append(txs, map[string]any{
				"id":           tx.ExternalID,
				"time":         tx.CreateTimeMs,
				"amount":       tx.AmountTiyin,
				"account":      tx.RawAccount,
				"create_time":  tx.CreateTimeMs,
				"perform_time": tx.PerformTimeMs,
				"cancel_time":  tx.CancelTimeMs,
				"transaction":  tx.ID.String(),
				"state":        tx.State,
				"reason":       reason,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"transactions": txs}, nil
}

func (s *service) paymeSetFiscalData(ctx context.Context, params map[string]any) (map[string]any, error) {
	paymeID, _ := params["id"].(string)
	if paymeID == "" {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		tx, err := u.Transactions().GetByProviderExternalID(ctx, domain.PaymentProviderPayme, paymeID)
		if err != nil {
			return err
		}
		if tx == nil {
			return &domain.PaymeError{Code: domain.PaymeErrReceiptNotFound}
		}
		return u.Transactions().UpdateFiscalData(ctx, tx.ID, params)
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *service) paymeChangePassword(ctx context.Context, params map[string]any) (map[string]any, error) {
	newPass, _ := params["password"].(string)
	if strings.TrimSpace(newPass) == "" {
		return nil, &domain.PaymeError{Code: domain.PaymeErrBadRequest}
	}
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		return u.Transactions().UpsertPaymeKey(ctx, &domain.PaymeKey{
			ID:             1,
			KeyValue:       newPass,
			EnvFingerprint: sha256Hex(s.paymeCfg.Key),
			UpdatedAt:      time.Now().UTC(),
		})
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"success": true}, nil
}

func (s *service) HandleClickPrepare(ctx context.Context, req ClickFormRequest) ClickResponse {
	if req.Action != "0" {
		return clickReply(req, domain.ClickErrNoAction, "", "")
	}
	if !s.verifyClickSignature(req, false) {
		return clickReply(req, domain.ClickErrSignFailed, "", "")
	}
	if req.ServiceID != s.clickCfg.ServiceID {
		return clickReply(req, domain.ClickErrBadRequest, "", "")
	}

	amountTiyin, err := parseClickAmountTiyin(req.Amount)
	if err != nil {
		return clickReply(req, domain.ClickErrWrongAmount, "", "")
	}
	orderID, err := uuid.Parse(strings.TrimSpace(req.MerchantTransID))
	if err != nil {
		return clickReply(req, domain.ClickErrNoOrder, "", "")
	}
	paydocID, err := strconv.ParseInt(strings.TrimSpace(req.ClickPaydocID), 10, 64)
	if err != nil {
		return clickReply(req, domain.ClickErrBadRequest, "", "")
	}

	o, err := s.orders.GetOrderForPayment(ctx, orderID)
	if err != nil {
		s.logger.ErrorContext(ctx, "click prepare get order failed", slog.Any("error", err))
		return clickReply(req, domain.ClickErrUpdateFailed, "", "")
	}

	var prepareID string
	clickErr := domain.ClickSuccess

	err = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		existing, err := u.Transactions().GetByProviderExternalIDForUpdate(ctx, domain.PaymentProviderClick, req.ClickTransID)
		if err != nil {
			return err
		}
		if existing != nil {
			if existing.State == domain.ClickStatePaid {
				clickErr = domain.ClickErrAlreadyPaid
				return nil
			}
			if existing.State == domain.ClickStateCancelled {
				clickErr = domain.ClickErrCancelled
				return nil
			}
			prepareID = existing.ID.String()
			return nil
		}

		if o == nil {
			clickErr = domain.ClickErrNoOrder
			return nil
		}
		if !o.IsOnlinePayment() || o.IsCancelled() {
			clickErr = domain.ClickErrBadRequest
			return nil
		}
		if o.IsPaid() {
			clickErr = domain.ClickErrAlreadyPaid
			return nil
		}
		if o.TotalAmount != amountTiyin {
			clickErr = domain.ClickErrWrongAmount
			return nil
		}

		tx := domain.NewPaymentTransaction(o.ID, domain.PaymentProviderClick, req.ClickTransID, amountTiyin, domain.ClickStatePrepared, nowMs())
		tx.PaydocID = &paydocID
		if err := u.Transactions().Add(ctx, tx); err != nil {
			return err
		}
		prepareID = tx.ID.String()
		return nil
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "click prepare failed", slog.Any("error", err))
		return clickReply(req, domain.ClickErrUpdateFailed, "", "")
	}
	return clickReply(req, clickErr, prepareID, "")
}

func (s *service) HandleClickComplete(ctx context.Context, req ClickFormRequest) ClickResponse {
	if req.Action != "1" {
		return clickReply(req, domain.ClickErrNoAction, "", "")
	}
	if !s.verifyClickSignature(req, true) {
		return clickReply(req, domain.ClickErrSignFailed, "", "")
	}
	if req.ServiceID != s.clickCfg.ServiceID {
		return clickReply(req, domain.ClickErrBadRequest, "", "")
	}

	amountTiyin, err := parseClickAmountTiyin(req.Amount)
	if err != nil {
		return clickReply(req, domain.ClickErrWrongAmount, "", "")
	}
	clickErrCode, err := strconv.Atoi(strings.TrimSpace(req.Error))
	if err != nil {
		return clickReply(req, domain.ClickErrBadRequest, "", "")
	}

	var confirmID string
	var fiscalTxID *uuid.UUID
	var orderSnap *grpcclient.OrderSnapshot
	respErr := domain.ClickSuccess

	err = s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		tx, err := u.Transactions().GetByProviderExternalIDForUpdate(ctx, domain.PaymentProviderClick, req.ClickTransID)
		if err != nil {
			return err
		}
		if tx == nil || tx.ID.String() != strings.TrimSpace(req.MerchantPrepareID) {
			respErr = domain.ClickErrNoTransaction
			return nil
		}
		if tx.AmountTiyin != amountTiyin {
			respErr = domain.ClickErrWrongAmount
			return nil
		}
		if tx.State == domain.ClickStatePaid {
			respErr = domain.ClickErrAlreadyPaid
			return nil
		}
		if tx.State == domain.ClickStateCancelled {
			respErr = domain.ClickErrCancelled
			return nil
		}

		if clickErrCode < 0 {
			tx.State = domain.ClickStateCancelled
			tx.CancelTimeMs = nowMs()
			note := strings.TrimSpace(req.ErrorNote)
			if note == "" {
				note = req.Error
			}
			tx.Note = &note
			tx.UpdatedAt = time.Now().UTC()
			if err := u.Transactions().Update(ctx, tx); err != nil {
				return err
			}
			respErr = domain.ClickErrCancelled
			return nil
		}

		o, err := s.orders.GetOrderForPayment(ctx, tx.OrderID)
		if err != nil {
			return err
		}
		if o == nil {
			respErr = domain.ClickErrNoOrder
			return nil
		}

		tx.State = domain.ClickStatePaid
		tx.PerformTimeMs = nowMs()
		tx.UpdatedAt = time.Now().UTC()
		if err := u.Transactions().Update(ctx, tx); err != nil {
			return err
		}
		confirmID = tx.ID.String()

		if !o.IsPaid() {
			ref := "Click " + req.ClickPaydocID
			if err := s.recordCompletedPayment(ctx, u, o, domain.PaymentProviderClick, ref, tx.AmountTiyin); err != nil {
				return err
			}
			fiscalTxID = &tx.ID
			orderSnap = o
		}
		return nil
	})
	if err != nil {
		s.logger.ErrorContext(ctx, "click complete failed", slog.Any("error", err))
		return clickReply(req, domain.ClickErrUpdateFailed, "", "")
	}

	if fiscalTxID != nil && s.clickFiscal != nil {
		s.clickFiscal.SendReceiptAsync(ctx, *fiscalTxID, orderSnap)
	}
	return clickReply(req, respErr, "", confirmID)
}

func (s *service) recordCompletedPayment(
	ctx context.Context,
	u uow.UnitOfWork,
	o *grpcclient.OrderSnapshot,
	provider domain.PaymentProvider,
	ref string,
	amountTiyin int64,
) error {
	currency := o.Currency
	if currency == "" {
		currency = "UZS"
	}
	p, err := u.Payments().GetByOrderID(ctx, o.ID)
	if err != nil && !errors.Is(err, domain.ErrPaymentNotFound) {
		return err
	}
	if p == nil {
		p = &domain.Payment{
			OrderID:           o.ID,
			Amount:            amountTiyin,
			Currency:          currency,
			Status:            domain.PaymentStatusCompleted,
			Provider:          provider,
			ProviderReference: ref,
		}
		if err := u.Payments().Create(ctx, p); err != nil {
			return err
		}
	} else {
		p.Status = domain.PaymentStatusCompleted
		p.Provider = provider
		p.ProviderReference = ref
		p.FailureReason = ""
		if err := u.Payments().UpdateStatus(ctx, p); err != nil {
			return err
		}
	}

	entries := domain.NewChargeLedgerEntries(p.ID, p.Amount, p.Currency)
	if err := u.Ledger().CreateBatch(ctx, entries); err != nil {
		return err
	}

	ev, err := domain.NewOutboxEvent(p.ID, domain.EventTypeSagaReplyPaymentCharged, SagaReplyPayload{
		SagaID:      o.ID,
		OrderID:     o.ID,
		PaymentID:   p.ID,
		Status:      string(p.Status),
		Provider:    string(provider),
		ProviderRef: ref,
	})
	if err != nil {
		return err
	}
	return u.Outbox().Record(ctx, ev)
}

func (s *service) recordRefundedPayment(ctx context.Context, u uow.UnitOfWork, orderID uuid.UUID, reason string) error {
	p, err := u.Payments().GetByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, domain.ErrPaymentNotFound) {
			return nil
		}
		return err
	}
	if p.Status == domain.PaymentStatusCompleted {
		p.Status = domain.PaymentStatusRefunded
		p.FailureReason = reason
		if err := u.Payments().UpdateStatus(ctx, p); err != nil {
			return err
		}
		entries := domain.NewRefundLedgerEntries(p.ID, p.Amount, p.Currency)
		if err := u.Ledger().CreateBatch(ctx, entries); err != nil {
			return err
		}
		ev, err := domain.NewOutboxEvent(p.ID, domain.EventTypeSagaReplyPaymentRefunded, SagaReplyPayload{
			SagaID:        orderID,
			OrderID:       orderID,
			PaymentID:     p.ID,
			Status:        string(p.Status),
			FailureReason: reason,
		})
		if err != nil {
			return err
		}
		return u.Outbox().Record(ctx, ev)
	}
	return nil
}

func (s *service) accountField() string {
	if s.paymeCfg.AccountField != "" {
		return s.paymeCfg.AccountField
	}
	return "order_id"
}

func (s *service) parsePaymeOrderID(params map[string]any) (uuid.UUID, error) {
	acc, ok := params["account"].(map[string]any)
	if !ok {
		return uuid.Nil, &domain.PaymeError{Code: domain.PaymeErrOrderNotFound, Data: s.accountField()}
	}
	raw, _ := acc[s.accountField()].(string)
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, &domain.PaymeError{Code: domain.PaymeErrOrderNotFound, Data: s.accountField()}
	}
	return id, nil
}

func (s *service) validatePayableOrder(o *grpcclient.OrderSnapshot, amountTiyin int64) error {
	if o == nil {
		return &domain.PaymeError{Code: domain.PaymeErrOrderNotFound, Data: s.accountField()}
	}
	if !o.IsOnlinePayment() {
		return &domain.PaymeError{Code: domain.PaymeErrCannotPerform, Data: s.accountField()}
	}
	if o.IsPaid() {
		return &domain.PaymeError{Code: domain.PaymeErrOrderPaid, Data: s.accountField()}
	}
	if o.IsCancelled() {
		return &domain.PaymeError{Code: domain.PaymeErrOrderClosed, Data: s.accountField()}
	}
	if o.TotalAmount != amountTiyin {
		return &domain.PaymeError{Code: domain.PaymeErrWrongAmount}
	}
	return nil
}

func (s *service) verifyClickSignature(req ClickFormRequest, withPrepareID bool) bool {
	var b strings.Builder
	b.WriteString(req.ClickTransID)
	b.WriteString(req.ServiceID)
	b.WriteString(s.clickCfg.SecretKey)
	b.WriteString(req.MerchantTransID)
	if withPrepareID {
		b.WriteString(req.MerchantPrepareID)
	}
	b.WriteString(req.Amount)
	b.WriteString(req.Action)
	b.WriteString(req.SignTime)

	sum := md5.Sum([]byte(b.String()))
	expected := hex.EncodeToString(sum[:])
	return hmac.Equal([]byte(expected), []byte(strings.ToLower(strings.TrimSpace(req.SignString))))
}

func parsePaymeAmount(params map[string]any) (int64, error) {
	f, ok := params["amount"].(float64)
	if !ok || f <= 0 || f != float64(int64(f)) {
		return 0, &domain.PaymeError{Code: domain.PaymeErrWrongAmount}
	}
	return int64(f), nil
}

func parseClickAmountTiyin(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "-") {
		return 0, domain.ErrInvalidAmount
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, domain.ErrInvalidAmount
	}
	sums, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || sums < 0 {
		return 0, domain.ErrInvalidAmount
	}
	var tiyin int64
	if len(parts) == 2 {
		frac := parts[1]
		if len(frac) > 2 {
			frac = frac[:2]
		} else if len(frac) == 1 {
			frac += "0"
		} else if len(frac) == 0 {
			frac = "00"
		}
		tiyin, err = strconv.ParseInt(frac, 10, 64)
		if err != nil || tiyin < 0 {
			return 0, domain.ErrInvalidAmount
		}
	}
	total := sums*100 + tiyin
	if total <= 0 {
		return 0, domain.ErrInvalidAmount
	}
	return total, nil
}

func formatTiyinAsSum(tiyin int64) string {
	return fmt.Sprintf("%d.%02d", tiyin/100, tiyin%100)
}

func clickReply(req ClickFormRequest, code int, prepareID, confirmID string) ClickResponse {
	var transID *int64
	if id, err := strconv.ParseInt(strings.TrimSpace(req.ClickTransID), 10, 64); err == nil {
		transID = &id
	}
	return ClickResponse{
		ClickTransID:      transID,
		MerchantTransID:   req.MerchantTransID,
		MerchantPrepareID: prepareID,
		MerchantConfirmID: confirmID,
		Error:             code,
		ErrorNote:         clickErrorNote(code),
	}
}

func clickErrorNote(code int) string {
	notes := map[int]string{
		domain.ClickSuccess:          "Success",
		domain.ClickErrSignFailed:    "SIGN CHECK FAILED!",
		domain.ClickErrWrongAmount:   "Incorrect parameter amount",
		domain.ClickErrNoAction:      "Action not found",
		domain.ClickErrAlreadyPaid:   "Already paid",
		domain.ClickErrNoOrder:       "Order does not exist",
		domain.ClickErrNoTransaction: "Transaction does not exist",
		domain.ClickErrUpdateFailed:  "Failed to update order",
		domain.ClickErrBadRequest:    "Error in request from click",
		domain.ClickErrCancelled:     "Transaction cancelled",
	}
	if n, ok := notes[code]; ok {
		return n
	}
	return "Unknown error"
}

func paymeErrorMessage(code int) map[string]string {
	msgs := map[int][3]string{
		domain.PaymeErrWrongMethodType: {"Метод запроса должен быть POST", "So'rov usuli POST bo'lishi kerak", "Request method must be POST"},
		domain.PaymeErrParseError:      {"Неверный JSON", "JSON noto'g'ri", "Invalid JSON"},
		domain.PaymeErrBadRequest:      {"Неверный запрос", "So'rov noto'g'ri", "Invalid request"},
		domain.PaymeErrNoSuchMethod:    {"Метод не найден", "Usul topilmadi", "Method not found"},
		domain.PaymeErrNoAccess:        {"Недостаточно привилегий", "Ruxsat yo'q", "Insufficient privileges"},
		domain.PaymeErrSystemError:     {"Системная ошибка", "Tizim xatosi", "System error"},
		domain.PaymeErrWrongAmount:     {"Неверная сумма", "Summa noto'g'ri", "Invalid amount"},
		domain.PaymeErrNotFound:        {"Транзакция не найдена", "Tranzaksiya topilmadi", "Transaction not found"},
		domain.PaymeErrCannotCancel:    {"Заказ выполнен, отменить нельзя", "Buyurtma bajarilgan, bekor qilib bo'lmaydi", "The order is complete and cannot be cancelled"},
		domain.PaymeErrCannotPerform:   {"Невозможно выполнить операцию", "Amalni bajarib bo'lmaydi", "Unable to perform the operation"},
		domain.PaymeErrOrderNotFound:   {"Заказ не найден", "Buyurtma topilmadi", "Order not found"},
		domain.PaymeErrOrderPaid:       {"Заказ уже оплачен", "Buyurtma allaqachon to'langan", "The order is already paid"},
		domain.PaymeErrOrderClosed:     {"Время оплаты заказа вышло", "Buyurtmani to'lash vaqti tugagan", "The time to pay for this order has run out"},
		domain.PaymeErrOrderBusy:       {"Заказ уже оплачивается", "Buyurtma to'lanmoqda", "The order is already being paid"},
		domain.PaymeErrReceiptNotFound: {"Чек не найден", "Chek topilmadi", "Receipt not found"},
	}
	m, ok := msgs[code]
	if !ok {
		m = msgs[domain.PaymeErrSystemError]
	}
	return map[string]string{"ru": m[0], "uz": m[1], "en": m[2]}
}

func nowMs() int64 {
	return time.Now().UnixMilli()
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
