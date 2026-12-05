package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/order"
	"github.com/Lama189/ecommerce-platform/api-gateway/pkg/contextutil"
	"github.com/go-chi/chi/v5"
)

type OrderHandler struct {
	uc order.UseCase
}

func NewOrderHandler(uc order.UseCase) *OrderHandler {
	return &OrderHandler{uc: uc}
}

type createOrderRequest struct {
	Items         []order.OrderItemInput `json:"items"`
	PaymentMethod string                 `json:"paymentMethod"`
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := contextutil.UserIDFromContext(r.Context())
	if !ok {
		SendError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.uc.CreateOrder(r.Context(), userID, req.Items, req.PaymentMethod)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusCreated, resp)
}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := contextutil.UserIDFromContext(r.Context())
	if !ok {
		SendError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := chi.URLParam(r, "id")
	resp, err := h.uc.GetOrder(r.Context(), id, userID)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := contextutil.UserIDFromContext(r.Context())
	if !ok {
		SendError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))

	resp, err := h.uc.ListOrders(r.Context(), userID, int32(page), int32(size))
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}
