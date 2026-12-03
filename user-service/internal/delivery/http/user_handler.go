package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Lama189/ecommerce-platform/user-service/internal/service/user"
	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	users user.Service
}

func NewUserHandler(users user.Service) *UserHandler {
	return &UserHandler{users: users}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	size, _ := strconv.Atoi(r.URL.Query().Get("size"))

	resp, err := h.users.GetUsers(r.Context(), page, size)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, resp)
}

func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		SendError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	resp, err := h.users.GetUserByID(r.Context(), id)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, resp)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		SendError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req user.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.users.UpdateUser(r.Context(), id, req)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, resp)
}

func (h *UserHandler) ChangeUserRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		SendError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	var req user.ChangeRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.users.ChangeUserRole(r.Context(), id, req)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, resp)
}
