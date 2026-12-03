package jwt

import (
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

// Claims represents the custom JWT payload issued by user-service.
type Claims struct {
	UserID int64    `json:"id"`
	Roles  []string `json:"roles"`
	jwt.RegisteredClaims
}

// JWK represents a single JSON Web Key in a JWKS response.
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKSet represents the /.well-known/jwks.json payload.
type JWKSet struct {
	Keys []JWK `json:"keys"`
}

// Service handles RS256 JWT signing, verification, and JWKS export.
type Service struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	kid        string
	ttl        time.Duration
}

// NewService loads RSA keypair from PEM files and initializes the JWT service.
func NewService(privateKeyPath, publicKeyPath string, ttl time.Duration) (*Service, error) {
	privBytes, err := os.ReadFile(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("read private key: %w", err)
	}
	privBlock, _ := pem.Decode(privBytes)
	if privBlock == nil {
		return nil, fmt.Errorf("decode private key pem: empty block")
	}

	var privKey *rsa.PrivateKey
	if k, err := x509.ParsePKCS1PrivateKey(privBlock.Bytes); err == nil {
		privKey = k
	} else {
		parsed, err8 := x509.ParsePKCS8PrivateKey(privBlock.Bytes)
		if err8 != nil {
			return nil, fmt.Errorf("parse private key: %w", err8)
		}
		var ok bool
		privKey, ok = parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("private key is not RSA")
		}
	}

	pubKey := &privKey.PublicKey
	if publicKeyPath != "" {
		pubBytes, err := os.ReadFile(publicKeyPath)
		if err != nil {
			return nil, fmt.Errorf("read public key: %w", err)
		}
		pubBlock, _ := pem.Decode(pubBytes)
		if pubBlock == nil {
			return nil, fmt.Errorf("decode public key pem: empty block")
		}
		parsedPub, err := x509.ParsePKIXPublicKey(pubBlock.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse public key: %w", err)
		}
		var ok bool
		pubKey, ok = parsedPub.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("public key is not RSA")
		}
	}

	return NewServiceWithKeys(privKey, pubKey, ttl), nil
}

// NewServiceWithKeys creates a JWT service directly from in-memory RSA keys (useful for tests).
func NewServiceWithKeys(privKey *rsa.PrivateKey, pubKey *rsa.PublicKey, ttl time.Duration) *Service {
	if pubKey == nil && privKey != nil {
		pubKey = &privKey.PublicKey
	}
	return &Service{
		privateKey: privKey,
		publicKey:  pubKey,
		kid:        computeKID(pubKey),
		ttl:        ttl,
	}
}

// GenerateAccessToken signs an RS256 access token for the given user.
func (s *Service) GenerateAccessToken(user *domain.User) (string, int64, error) {
	now := time.Now().UTC()
	exp := now.Add(s.ttl)

	claims := Claims{
		UserID: user.ID,
		Roles:  []string{string(user.Role)},
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.Username,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.kid

	signed, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", 0, fmt.Errorf("sign token: %w", err)
	}

	return signed, int64(s.ttl.Seconds()), nil
}

// ValidateToken parses and verifies an RS256 JWT and returns its claims.
func (s *Service) ValidateToken(tokenStr string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.publicKey, nil
	})
	if err != nil || !token.Valid {
		return nil, domain.ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || claims.Subject == "" {
		return nil, domain.ErrInvalidToken
	}

	return claims, nil
}

// JWKSet returns the public RSA key formatted as a JSON Web Key Set.
func (s *Service) JWKSet() JWKSet {
	nBytes := s.publicKey.N.Bytes()
	eBytes := big.NewInt(int64(s.publicKey.E)).Bytes()

	return JWKSet{
		Keys: []JWK{
			{
				Kty: "RSA",
				Use: "sig",
				Alg: "RS256",
				Kid: s.kid,
				N:   base64.RawURLEncoding.EncodeToString(nBytes),
				E:   base64.RawURLEncoding.EncodeToString(eBytes),
			},
		},
	}
}

func computeKID(pub *rsa.PublicKey) string {
	if pub == nil {
		return "default"
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "default"
	}
	sum := sha256.Sum256(der)
	return base64.RawURLEncoding.EncodeToString(sum[:8])
}
