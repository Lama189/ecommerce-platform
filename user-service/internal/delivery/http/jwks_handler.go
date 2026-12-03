package http

import (
	"net/http"

	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
)

// JWKSProvider provides the public JSON Web Key Set.
type JWKSProvider interface {
	JWKSet() jwt.JWKSet
}

// JWKSHandler serves the public JWKS endpoint.
type JWKSHandler struct {
	provider JWKSProvider
}

// NewJWKSHandler creates a new JWKSHandler.
func NewJWKSHandler(provider JWKSProvider) *JWKSHandler {
	return &JWKSHandler{provider: provider}
}

// GetJWKS returns the public RSA keys in JWKS format.
func (h *JWKSHandler) GetJWKS(w http.ResponseWriter, _ *http.Request) {
	SendJSON(w, http.StatusOK, h.provider.JWKSet())
}
