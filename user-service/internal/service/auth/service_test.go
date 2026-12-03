package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
	"golang.org/x/crypto/bcrypt"
)

type mockUserReader struct {
	users map[string]*domain.User
}

func (m *mockUserReader) GetByUsername(_ context.Context, username string) (*domain.User, error) {
	u, ok := m.users[username]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}

func TestAuthService_LoginAndRefresh(t *testing.T) {
	privKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	jwtSvc := jwt.NewServiceWithKeys(privKey, &privKey.PublicKey, 15*time.Minute)

	hash, _ := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	reader := &mockUserReader{
		users: map[string]*domain.User{
			"alice": {
				ID:       1,
				Username: "alice",
				Password: string(hash),
				Role:     domain.RoleUser,
				Active:   true,
			},
			"blocked": {
				ID:       2,
				Username: "blocked",
				Password: string(hash),
				Role:     domain.RoleUser,
				Active:   false,
			},
		},
	}

	svc := NewService(reader, jwtSvc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	basic := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:secret123"))
	resp, err := svc.Login(ctx, basic)
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if resp.Token == "" || resp.ExpiresIn != 900 {
		t.Fatalf("unexpected token response: %+v", resp)
	}

	refreshed, err := svc.Refresh(ctx, "Bearer "+resp.Token)
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	if refreshed.Token == "" {
		t.Fatal("expected non-empty refreshed token")
	}

	badBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("alice:wrong"))
	_, err = svc.Login(ctx, badBasic)
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	blockedBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("blocked:secret123"))
	_, err = svc.Login(ctx, blockedBasic)
	if !errors.Is(err, domain.ErrUserInactive) {
		t.Fatalf("expected ErrUserInactive, got %v", err)
	}
}
