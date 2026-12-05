package http

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/payment"
	"github.com/Lama189/ecommerce-platform/api-gateway/pkg/contextutil"
	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
	"github.com/go-chi/chi/v5"
)

type PaymentHandler struct {
	uc payment.UseCase
}

func NewPaymentHandler(uc payment.UseCase) *PaymentHandler {
	return &PaymentHandler{uc: uc}
}

func (h *PaymentHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := contextutil.UserIDFromContext(r.Context())
	if !ok {
		SendError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req payment.CheckoutRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	resp, err := h.uc.CreateCheckoutLink(r.Context(), userID, req)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *PaymentHandler) PaymeRPC(w http.ResponseWriter, r *http.Request) {
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		SendJSON(w, http.StatusOK, map[string]any{
			"error": map[string]any{"code": -32700, "message": map[string]string{"ru": "Неверный JSON", "uz": "JSON noto'g'ri", "en": "Invalid JSON"}},
		})
		return
	}
	respBytes, err := h.uc.HandlePaymeRPC(r.Context(), r.Header.Get("Authorization"), rawBody)
	if err != nil {
		SendJSON(w, http.StatusOK, map[string]any{
			"error": map[string]any{"code": -32400, "message": map[string]string{"ru": "Системная ошибка", "uz": "Tizim xatosi", "en": "System error"}},
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(respBytes)
}

func (h *PaymentHandler) ClickPrepare(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		SendJSON(w, http.StatusOK, payment.ClickResponseDTO{Error: -8, ErrorNote: "Error in request from click"})
		return
	}
	resp, err := h.uc.HandleClickPrepare(r.Context(), parseClickForm(r))
	if err != nil {
		SendJSON(w, http.StatusOK, payment.ClickResponseDTO{Error: -7, ErrorNote: "Failed to update order"})
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *PaymentHandler) ClickComplete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		SendJSON(w, http.StatusOK, payment.ClickResponseDTO{Error: -8, ErrorNote: "Error in request from click"})
		return
	}
	resp, err := h.uc.HandleClickComplete(r.Context(), parseClickForm(r))
	if err != nil {
		SendJSON(w, http.StatusOK, payment.ClickResponseDTO{Error: -7, ErrorNote: "Failed to update order"})
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func parseClickForm(r *http.Request) payment.ClickFormDTO {
	return payment.ClickFormDTO{
		ClickTransID:      r.PostFormValue("click_trans_id"),
		ServiceID:         r.PostFormValue("service_id"),
		ClickPaydocID:     r.PostFormValue("click_paydoc_id"),
		MerchantTransID:   r.PostFormValue("merchant_trans_id"),
		MerchantPrepareID: r.PostFormValue("merchant_prepare_id"),
		Amount:            r.PostFormValue("amount"),
		Action:            r.PostFormValue("action"),
		Error:             r.PostFormValue("error"),
		ErrorNote:         r.PostFormValue("error_note"),
		SignTime:          r.PostFormValue("sign_time"),
		SignString:        r.PostFormValue("sign_string"),
	}
}

func (h *PaymentHandler) GetByOrderID(w http.ResponseWriter, r *http.Request) {
	orderID := chi.URLParam(r, "orderId")
	resp, err := h.uc.GetByOrderID(r.Context(), orderID)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *PaymentHandler) GetGatewayClearingBalance(w http.ResponseWriter, r *http.Request) {
	resp, err := h.uc.GetLedgerBalance(r.Context(), paymentv1.LedgerAccount_LEDGER_ACCOUNT_GATEWAY_CLEARING)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *PaymentHandler) GetMerchantRevenueBalance(w http.ResponseWriter, r *http.Request) {
	resp, err := h.uc.GetLedgerBalance(r.Context(), paymentv1.LedgerAccount_LEDGER_ACCOUNT_MERCHANT_REVENUE)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *PaymentHandler) CheckLedgerIntegrity(w http.ResponseWriter, r *http.Request) {
	resp, err := h.uc.CheckLedgerIntegrity(r.Context())
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}
