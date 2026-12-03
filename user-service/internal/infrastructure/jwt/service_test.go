package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
)

func TestService_GenerateValidateAndJWKS(t *testing.T) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}

	svc := NewServiceWithKeys(privKey, &privKey.PublicKey, 15*time.Minute)
	u := &domain.User{
		ID:       42,
		Username: "alice",
		Role:     domain.RoleAdmin,
		Active:   true,
	}

	token, ttl, err := svc.GenerateAccessToken(u)
	if err != nil {
		t.Fatalf("GenerateAccessToken: %v", err)
	}
	if token == "" || ttl != 900 {
		t.Fatalf("unexpected token or ttl: ttl=%d", ttl)
	}

	claims, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken: %v", err)
	}
	if claims.Subject != "alice" || claims.UserID != 42 || len(claims.Roles) != 1 || claims.Roles[0] != "ADMIN" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	jwks := svc.JWKSet()
	if len(jwks.Keys) != 1 {
		t.Fatalf("expected 1 jwk, got %d", len(jwks.Keys))
	}
	if jwks.Keys[0].Kty != "RSA" || jwks.Keys[0].Alg != "RS256" || jwks.Keys[0].N == "" || jwks.Keys[0].E == "" {
		t.Fatalf("unexpected jwk: %+v", jwks.Keys[0])
	}
}

func TestService_ValidateToken_Invalid(t *testing.T) {
	privKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	svc := NewServiceWithKeys(privKey, &privKey.PublicKey, 15*time.Minute)

	_, err := svc.ValidateToken("not-a-jwt")
	if !errors.Is(err, domain.ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}
