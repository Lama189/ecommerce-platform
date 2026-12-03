package http

import (
	"net/http"

	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
)

type JWKSProvider interface {
	JWKSet() jwt.JWKSet
}

type JWKSHandler struct {
	provider JWKSProvider
}

func NewJWKSHandler(provider JWKSProvider) *JWKSHandler {
	return &JWKSHandler{provider: provider}
}

func (h *JWKSHandler) GetJWKS(w http.ResponseWriter, _ *http.Request) {
	SendJSON(w, http.StatusOK, h.provider.JWKSet())
}
