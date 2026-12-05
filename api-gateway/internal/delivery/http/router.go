package http

import (
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/Lama189/ecommerce-platform/api-gateway/docs"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/jwt"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/ratelimit"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

type RateLimitConfig struct {
	Limiter ratelimit.Limiter
	AuthRPS int
	APIRPS  int
}

func NewRouter(
	productHandler *ProductHandler,
	orderHandler *OrderHandler,
	paymentHandler *PaymentHandler,
	tokenValidator jwt.TokenValidator,
	rateLimit RateLimitConfig,
	userServiceURL string,
	log *slog.Logger,
) *chi.Mux {
	if log == nil {
		log = slog.Default()
	}

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(requestIDContextMiddleware)
	r.Use(middleware.RealIP)
	r.Use(requestLoggingMiddleware(log))
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		SendJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Handle("/metrics", promhttp.Handler())
	r.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(docs.OpenAPISpec)
	})
	r.Get("/swagger-ui.html", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(swaggerUIHTML))
	})

	if userServiceURL != "" {
		if target, err := url.Parse(userServiceURL); err == nil {
			proxy := httputil.NewSingleHostReverseProxy(target)
			proxy.Transport = otelhttp.NewTransport(http.DefaultTransport)
			r.Group(func(r chi.Router) {
				r.Use(RateLimitMiddleware(rateLimit.Limiter, "auth", rateLimit.AuthRPS, time.Second, log))
				r.Handle("/api/v1/auth/*", proxy)
			})
			r.Group(func(r chi.Router) {
				r.Use(RateLimitMiddleware(rateLimit.Limiter, "api", rateLimit.APIRPS, time.Second, log))
				r.Handle("/api/v1/users", proxy)
				r.Handle("/api/v1/users/*", proxy)
			})
		}
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(RateLimitMiddleware(rateLimit.Limiter, "api", rateLimit.APIRPS, time.Second, log))
		r.Route("/products", func(r chi.Router) {
			r.Get("/", productHandler.ListProducts)
			r.Get("/{id}", productHandler.GetProduct)

			r.Group(func(r chi.Router) {
				r.Use(AuthMiddleware(tokenValidator))
				r.Use(RequireRoles("ADMIN", "SUPER_ADMIN"))
				r.Post("/", productHandler.CreateProduct)
				r.Put("/{id}", productHandler.UpdateProduct)
				r.Patch("/{id}/stock", productHandler.AdjustStock)
			})
		})

		r.Route("/orders", func(r chi.Router) {
			r.Use(AuthMiddleware(tokenValidator))
			r.Post("/", orderHandler.CreateOrder)
			r.Get("/", orderHandler.ListOrders)
			r.Get("/{id}", orderHandler.GetOrder)
		})

		r.Route("/payments", func(r chi.Router) {
			r.Post("/payme", paymentHandler.PaymeRPC)
			r.Post("/click/prepare", paymentHandler.ClickPrepare)
			r.Post("/click/complete", paymentHandler.ClickComplete)

			r.Group(func(r chi.Router) {
				r.Use(AuthMiddleware(tokenValidator))
				r.Post("/checkout", paymentHandler.Checkout)
				r.Get("/{orderId}", paymentHandler.GetByOrderID)
			})
		})

		r.Route("/admin/ledger", func(r chi.Router) {
			r.Use(AuthMiddleware(tokenValidator))
			r.Use(RequireRoles("ADMIN", "SUPER_ADMIN"))
			r.Get("/balance/gateway-clearing", paymentHandler.GetGatewayClearingBalance)
			r.Get("/balance/merchant-revenue", paymentHandler.GetMerchantRevenueBalance)
			r.Get("/integrity-check", paymentHandler.CheckLedgerIntegrity)
		})
	})

	return r
}

func requestLoggingMiddleware(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			log.InfoContext(r.Context(), "http request",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", ww.Status()),
				slog.Duration("duration", time.Since(start)),
			)
		})
	}
}

const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>ecommerce-platform API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
<div id="swagger-ui"></div>
<script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
<script>
  SwaggerUIBundle({ url: "/openapi.yaml", dom_id: "#swagger-ui" });
</script>
</body>
</html>`
