package auth

import (
	"context"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
)

type UserReader interface {
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
}

type TokenManager interface {
	GenerateAccessToken(user *domain.User) (string, int64, error)
	ValidateToken(tokenStr string) (*jwt.Claims, error)
}

type Service interface {
	Login(ctx context.Context, authHeader string) (*TokenResponse, error)
	Refresh(ctx context.Context, bearerHeader string) (*TokenResponse, error)
}
