package http

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/jwt"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/ratelimit"
	"github.com/Lama189/ecommerce-platform/api-gateway/pkg/contextutil"
	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"github.com/go-chi/chi/v5/middleware"
)

func requestIDContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if reqID := middleware.GetReqID(r.Context()); reqID != "" {
			r = r.WithContext(pkglogger.WithRequestID(r.Context(), reqID))
		}
		next.ServeHTTP(w, r)
	})
}

func AuthMiddleware(validator jwt.TokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				SendError(w, http.StatusUnauthorized, "authorization header required")
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || parts[0] != "Bearer" {
				SendError(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			claims, err := validator.ValidateAccessToken(parts[1])
			if err != nil {
				if errors.Is(err, jwt.ErrTokenExpired) {
					SendError(w, http.StatusUnauthorized, "token has expired")
				} else {
					SendError(w, http.StatusUnauthorized, "invalid or malformed token")
				}
				return
			}

			ctx := contextutil.WithUserID(r.Context(), claims.UserID)
			ctx = contextutil.WithUserRoles(ctx, claims.Roles)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRoles(allowed ...string) func(http.Handler) http.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[strings.ToUpper(r)] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roles, ok := contextutil.UserRolesFromContext(r.Context())
			if !ok || len(roles) == 0 {
				SendError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			for _, role := range roles {
				if _, exists := allowedSet[strings.ToUpper(role)]; exists {
					next.ServeHTTP(w, r)
					return
				}
			}

			SendError(w, http.StatusForbidden, "insufficient permissions")
		})
	}
}

func RateLimitMiddleware(limiter ratelimit.Limiter, prefix string, limit int, window time.Duration, log *slog.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	return func(next http.Handler) http.Handler {
		if limiter == nil || limit <= 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			subject := r.RemoteAddr
			if uid, ok := contextutil.UserIDFromContext(r.Context()); ok {
				subject = fmt.Sprintf("user:%d", uid)
			}
			key := fmt.Sprintf("rl:%s:%s", prefix, subject)

			allowed, err := limiter.Allow(r.Context(), key, limit, window)
			if err != nil {
				log.WarnContext(r.Context(), "rate limiter error, failing open", slog.Any("error", err))
				next.ServeHTTP(w, r)
				return
			}
			if !allowed {
				SendError(w, http.StatusTooManyRequests, "rate limit exceeded")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
