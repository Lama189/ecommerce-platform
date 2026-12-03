package http

import (
	"context"
	"net/http"
	"time"

	"github.com/Lama189/ecommerce-platform/user-service/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// DBPinger checks database connectivity for readiness probes.
type DBPinger interface {
	Ping(ctx context.Context) error
}

// NewRouter configures the chi HTTP router for user-service.
func NewRouter(
	authHandler *AuthHandler,
	userHandler *UserHandler,
	jwksHandler *JWKSHandler,
	validator TokenValidator,
	dbPinger DBPinger,
) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(requestIDContextMiddleware)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if dbPinger != nil {
			if err := dbPinger.Ping(ctx); err != nil {
				SendJSON(w, http.StatusServiceUnavailable, map[string]string{
					"status":     "unhealthy",
					"dependency": "postgres",
				})
				return
			}
		}

		SendJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Handle("/metrics", promhttp.Handler())
	r.Get("/.well-known/jwks.json", jwksHandler.GetJWKS)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
		})

		r.Route("/users", func(r chi.Router) {
			r.Use(AuthMiddleware(validator))

			r.Group(func(r chi.Router) {
				r.Use(RequireRoles(domain.RoleAdmin, domain.RoleSuperAdmin))
				r.Get("/", userHandler.GetUsers)
				r.Get("/{id}", userHandler.GetUserByID)
				r.Patch("/{id}", userHandler.UpdateUser)
			})

			r.Group(func(r chi.Router) {
				r.Use(RequireRoles(domain.RoleSuperAdmin))
				r.Patch("/{id}/role", userHandler.ChangeUserRole)
			})
		})
	})

	return r
}
