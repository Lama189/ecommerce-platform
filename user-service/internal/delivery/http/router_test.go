package http

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
	"github.com/Lama189/ecommerce-platform/user-service/internal/service/auth"
	"github.com/Lama189/ecommerce-platform/user-service/internal/service/user"
)

type stubUserService struct{}

func (s *stubUserService) CreateUser(_ context.Context, req user.RegisterRequest) (*user.UserResponse, error) {
	return &user.UserResponse{ID: 1, Username: req.Username, Email: req.Email, Role: "user", Active: true}, nil
}
func (s *stubUserService) GetUsers(_ context.Context, page, size int) (*user.UserPageResponse, error) {
	return &user.UserPageResponse{Content: []*user.UserResponse{}, Page: page, Size: size}, nil
}
func (s *stubUserService) GetUserByID(_ context.Context, id int64) (*user.UserResponse, error) {
	return &user.UserResponse{ID: id, Username: "alice", Role: "user", Active: true}, nil
}
func (s *stubUserService) UpdateUser(_ context.Context, id int64, _ user.UpdateUserRequest) (*user.UserResponse, error) {
	return &user.UserResponse{ID: id, Username: "alice", Role: "user", Active: true}, nil
}
func (s *stubUserService) ChangeUserRole(_ context.Context, id int64, req user.ChangeRoleRequest) (*user.UserResponse, error) {
	return &user.UserResponse{ID: id, Username: "alice", Role: req.Role, Active: true}, nil
}

type stubAuthService struct{}

func (s *stubAuthService) Login(_ context.Context, _ string) (*auth.TokenResponse, error) {
	return &auth.TokenResponse{Token: "tok", ExpiresIn: 900}, nil
}
func (s *stubAuthService) Refresh(_ context.Context, _ string) (*auth.TokenResponse, error) {
	return &auth.TokenResponse{Token: "tok2", ExpiresIn: 900}, nil
}

type stubPinger struct{}

func (s *stubPinger) Ping(_ context.Context) error { return nil }

func TestRouter_RBACAndEndpoints(t *testing.T) {
	privKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	jwtSvc := jwt.NewServiceWithKeys(privKey, &privKey.PublicKey, 15*time.Minute)

	router := NewRouter(
		NewAuthHandler(&stubUserService{}, &stubAuthService{}),
		NewUserHandler(&stubUserService{}),
		NewJWKSHandler(jwtSvc),
		jwtSvc,
		&stubPinger{},
	)

	userToken, _, _ := jwtSvc.GenerateAccessToken(&domain.User{ID: 1, Username: "u", Role: domain.RoleUser})
	adminToken, _, _ := jwtSvc.GenerateAccessToken(&domain.User{ID: 2, Username: "a", Role: domain.RoleAdmin})
	superToken, _, _ := jwtSvc.GenerateAccessToken(&domain.User{ID: 3, Username: "sa", Role: domain.RoleSuperAdmin})

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		body       any
		wantStatus int
	}{
		{"jwks public", http.MethodGet, "/.well-known/jwks.json", "", nil, http.StatusOK},
		{"healthz", http.MethodGet, "/healthz", "", nil, http.StatusOK},
		{"register", http.MethodPost, "/api/v1/auth/register", "", map[string]string{"username": "u"}, http.StatusCreated},
		{"users unauthenticated", http.MethodGet, "/api/v1/users", "", nil, http.StatusUnauthorized},
		{"users forbidden for USER", http.MethodGet, "/api/v1/users", userToken, nil, http.StatusForbidden},
		{"users allowed for ADMIN", http.MethodGet, "/api/v1/users", adminToken, nil, http.StatusOK},
		{"role change forbidden for ADMIN", http.MethodPatch, "/api/v1/users/1/role", adminToken, map[string]string{"role": "admin"}, http.StatusForbidden},
		{"role change allowed for SUPER_ADMIN", http.MethodPatch, "/api/v1/users/1/role", superToken, map[string]string{"role": "admin"}, http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var bodyBytes []byte
			if tc.body != nil {
				bodyBytes, _ = json.Marshal(tc.body)
			}
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewReader(bodyBytes))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}
}
