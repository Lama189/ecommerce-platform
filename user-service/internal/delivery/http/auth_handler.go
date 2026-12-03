package http

import (
	"encoding/json"
	"net/http"

	"github.com/Lama189/ecommerce-platform/user-service/internal/service/auth"
	"github.com/Lama189/ecommerce-platform/user-service/internal/service/user"
)

// AuthHandler handles registration, login, and token refresh endpoints.
type AuthHandler struct {
	users user.Service
	auth  auth.Service
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(users user.Service, authSvc auth.Service) *AuthHandler {
	return &AuthHandler{
		users: users,
		auth:  authSvc,
	}
}

// Register creates a new user account.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req user.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.users.CreateUser(r.Context(), req)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusCreated, resp)
}

// Login authenticates a user via Basic auth and issues a JWT.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	resp, err := h.auth.Login(r.Context(), authHeader)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, resp)
}

// Refresh validates the current Bearer token and issues a fresh JWT.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	resp, err := h.auth.Refresh(r.Context(), authHeader)
	if err != nil {
		HandleDomainError(w, err)
		return
	}

	SendJSON(w, http.StatusOK, resp)
}
