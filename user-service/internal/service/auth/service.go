package auth

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type service struct {
	users  UserReader
	tokens TokenManager
	logger *slog.Logger
}

// NewService creates a new authentication service.
func NewService(users UserReader, tokens TokenManager, logger *slog.Logger) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		users:  users,
		tokens: tokens,
		logger: logger,
	}
}

func (s *service) Login(ctx context.Context, authHeader string) (*TokenResponse, error) {
	username, password, err := parseBasicAuth(authHeader)
	if err != nil {
		return nil, err
	}

	u, err := s.users.GetByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	if !u.Active {
		return nil, domain.ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	token, expiresIn, err := s.tokens.GenerateAccessToken(u)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "user logged in", slog.Int64("user_id", u.ID), slog.String("username", u.Username))
	return &TokenResponse{
		Token:     token,
		ExpiresIn: expiresIn,
	}, nil
}

func (s *service) Refresh(ctx context.Context, bearerHeader string) (*TokenResponse, error) {
	rawToken, err := parseBearerToken(bearerHeader)
	if err != nil {
		return nil, err
	}

	claims, err := s.tokens.ValidateToken(rawToken)
	if err != nil {
		return nil, err
	}

	u, err := s.users.GetByUsername(ctx, claims.Subject)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.ErrInvalidToken
		}
		return nil, err
	}

	if !u.Active {
		return nil, domain.ErrUserInactive
	}

	token, expiresIn, err := s.tokens.GenerateAccessToken(u)
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "token refreshed", slog.Int64("user_id", u.ID))
	return &TokenResponse{
		Token:     token,
		ExpiresIn: expiresIn,
	}, nil
}

func parseBasicAuth(header string) (string, string, error) {
	const prefix = "Basic "
	if !strings.HasPrefix(header, prefix) {
		return "", "", domain.ErrInvalidAuthHeader
	}

	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(header, prefix))
	if err != nil {
		return "", "", domain.ErrInvalidAuthHeader
	}

	username, password, ok := strings.Cut(string(decoded), ":")
	if !ok || strings.TrimSpace(username) == "" || password == "" {
		return "", "", domain.ErrInvalidAuthHeader
	}

	return username, password, nil
}

func parseBearerToken(header string) (string, error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", domain.ErrInvalidAuthHeader
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	if token == "" {
		return "", domain.ErrInvalidAuthHeader
	}
	return token, nil
}
