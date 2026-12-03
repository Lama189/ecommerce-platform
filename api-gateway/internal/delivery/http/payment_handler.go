package http

import (
	"net/http"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/payment"
	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
	"github.com/go-chi/chi/v5"
)

type PaymentHandler struct {
	uc payment.UseCase
}

func NewPaymentHandler(uc payment.UseCase) *PaymentHandler {
	return &PaymentHandler{uc: uc}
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
