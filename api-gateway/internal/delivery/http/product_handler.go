package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/product"
	"github.com/go-chi/chi/v5"
)

type ProductHandler struct {
	uc product.UseCase
}

func NewProductHandler(uc product.UseCase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))

	resp, err := h.uc.ListProducts(r.Context(), int32(page), int32(size))
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	resp, err := h.uc.GetProduct(r.Context(), id)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var input product.CreateProductInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.uc.CreateProduct(r.Context(), input)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusCreated, resp)
}

func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var input product.UpdateProductInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.uc.UpdateProduct(r.Context(), id, input)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}

type adjustStockRequest struct {
	Delta int32 `json:"delta"`
}

func (h *ProductHandler) AdjustStock(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req adjustStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.uc.AdjustStock(r.Context(), id, req.Delta)
	if err != nil {
		HandleGRPCError(w, err)
		return
	}
	SendJSON(w, http.StatusOK, resp)
}
