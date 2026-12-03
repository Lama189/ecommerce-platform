package http

import (
	"context"
	"net/http"
	"strings"

	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
	"github.com/go-chi/chi/v5/middleware"
)

type claimsCtxKey string

const userClaimsKey claimsCtxKey = "user_claims"

// TokenValidator validates Bearer JWT strings.
type TokenValidator interface {
	ValidateToken(tokenStr string) (*jwt.Claims, error)
}

func requestIDContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if reqID := middleware.GetReqID(r.Context()); reqID != "" {
			r = r.WithContext(pkglogger.WithRequestID(r.Context(), reqID))
		}
		next.ServeHTTP(w, r)
	})
}

// AuthMiddleware validates the Bearer token and attaches claims to the request context.
func AuthMiddleware(validator TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			const prefix = "Bearer "
			if !strings.HasPrefix(authHeader, prefix) {
				SendError(w, http.StatusUnauthorized, "missing or invalid authorization header")
				return
			}

			tokenStr := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
			if tokenStr == "" {
				SendError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}

			claims, err := validator.ValidateToken(tokenStr)
			if err != nil {
				SendError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRoles ensures the authenticated user holds at least one of the allowed roles.
func RequireRoles(allowed ...domain.Role) func(http.Handler) http.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[string(r)] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(userClaimsKey).(*jwt.Claims)
			if !ok || claims == nil {
				SendError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			for _, role := range claims.Roles {
				if _, exists := allowedSet[strings.ToUpper(role)]; exists {
					next.ServeHTTP(w, r)
					return
				}
			}

			SendError(w, http.StatusForbidden, "insufficient permissions")
		})
	}
}
