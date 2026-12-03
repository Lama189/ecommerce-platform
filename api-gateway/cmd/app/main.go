package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/config"
	deliveryHTTP "github.com/Lama189/ecommerce-platform/api-gateway/internal/delivery/http"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/jwt"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/ratelimit"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/order"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/payment"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/product"
	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.MustLoad()
	logger := pkglogger.New(cfg.Log.Level, cfg.Log.Format, "api-gateway")
	slog.SetDefault(logger)

	shutdownTracer, err := tracing.Init(ctx, tracing.Config{
		Enabled:     cfg.Tracing.Enabled,
		Endpoint:    cfg.Tracing.Endpoint,
		ServiceName: "api-gateway",
		SampleRate:  cfg.Tracing.SampleRate,
	})
	if err != nil {
		logger.Warn("failed to init tracer", slog.Any("error", err))
	}

	grpcManager := grpcclient.NewManager(logger.With("component", "grpc_manager"))
	defer grpcManager.Close()

	productConn, err := grpcManager.GetConn(ctx, cfg.Services.Product.ProductAddr)
	if err != nil {
		logger.Error("failed to connect to product-service", slog.Any("error", err))
		os.Exit(1)
	}
	orderConn, err := grpcManager.GetConn(ctx, cfg.Services.Order.OrderAddr)
	if err != nil {
		logger.Error("failed to connect to order-service", slog.Any("error", err))
		os.Exit(1)
	}
	paymentConn, err := grpcManager.GetConn(ctx, cfg.Services.Payment.PaymentAddr)
	if err != nil {
		logger.Error("failed to connect to payment-service", slog.Any("error", err))
		os.Exit(1)
	}

	productClient := grpcclient.NewProductClient(productConn, cfg.Services.Product.ProductTimeout)
	orderClient := grpcclient.NewOrderClient(orderConn, cfg.Services.Order.OrderTimeout)
	paymentClient := grpcclient.NewPaymentClient(paymentConn, cfg.Services.Payment.PaymentTimeout)

	productUC := product.NewUseCase(productClient)
	orderUC := order.NewUseCase(orderClient)
	paymentUC := payment.NewUseCase(paymentClient)

	productHandler := deliveryHTTP.NewProductHandler(productUC)
	orderHandler := deliveryHTTP.NewOrderHandler(orderUC)
	paymentHandler := deliveryHTTP.NewPaymentHandler(paymentUC)

	var limiter ratelimit.Limiter
	if cfg.Redis.Enabled {
		rdb := redis.NewClient(&redis.Options{
			Addr:     cfg.Redis.Addr,
			Password: cfg.Redis.Password,
		})
		defer rdb.Close()
		limiter = ratelimit.NewRedisLimiter(rdb)
	}

	jwtValidator := jwt.NewJWKSValidator(cfg.JWT.JWKSURL, cfg.JWT.CacheTTL)
	router := deliveryHTTP.NewRouter(
		productHandler,
		orderHandler,
		paymentHandler,
		jwtValidator,
		deliveryHTTP.RateLimitConfig{
			Limiter: limiter,
			AuthRPS: cfg.Redis.AuthRPS,
			APIRPS:  cfg.Redis.APIRPS,
		},
		cfg.Services.UserHTTPURL,
		logger,
	)

	httpServer := &http.Server{
		Addr:         cfg.HTTP.Port,
		Handler:      otelhttp.NewHandler(router, "api-gateway"),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	go func() {
		logger.Info("starting api-gateway HTTP server", slog.String("port", cfg.HTTP.Port))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	logger.Info("shutting down api-gateway")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown HTTP server gracefully", slog.Any("error", err))
	}
	if shutdownTracer != nil {
		if err := shutdownTracer(shutdownCtx); err != nil {
			logger.Error("failed to shutdown tracer", slog.Any("error", err))
		}
	}

	logger.Info("api-gateway exited properly")
}
