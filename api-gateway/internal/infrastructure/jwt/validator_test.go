package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestJWKSValidator_ValidateFromEndpoint(t *testing.T) {
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		set := jwkSet{
			Keys: []jwk{
				{
					Kty: "RSA",
					Use: "sig",
					Alg: "RS256",
					Kid: "test-kid",
					N:   base64.RawURLEncoding.EncodeToString(privKey.N.Bytes()),
					E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(privKey.E)).Bytes()),
				},
			},
		}
		_ = json.NewEncoder(w).Encode(set)
	}))
	defer srv.Close()

	validator := NewJWKSValidator(srv.URL, time.Minute)

	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, UserClaims{
		UserID: 10,
		Roles:  []string{"ADMIN"},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "admin",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
		},
	})
	tok.Header["kid"] = "test-kid"
	signed, err := tok.SignedString(privKey)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	claims, err := validator.ValidateAccessToken(signed)
	if err != nil {
		t.Fatalf("ValidateAccessToken: %v", err)
	}
	if claims.UserID != 10 || len(claims.Roles) != 1 || claims.Roles[0] != "ADMIN" {
		t.Fatalf("unexpected claims: %+v", claims)
	}

	expiredTok := jwt.NewWithClaims(jwt.SigningMethodRS256, UserClaims{
		UserID: 10,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Minute)),
		},
	})
	expiredTok.Header["kid"] = "test-kid"
	expiredSigned, _ := expiredTok.SignedString(privKey)

	_, err = validator.ValidateAccessToken(expiredSigned)
	if !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("expected ErrTokenExpired, got %v", err)
	}
}
