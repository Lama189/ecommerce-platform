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

	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/Lama189/ecommerce-platform/user-service/internal/config"
	deliveryHTTP "github.com/Lama189/ecommerce-platform/user-service/internal/delivery/http"
	"github.com/Lama189/ecommerce-platform/user-service/internal/infrastructure/jwt"
	"github.com/Lama189/ecommerce-platform/user-service/internal/repository/postgres"
	"github.com/Lama189/ecommerce-platform/user-service/internal/service/auth"
	"github.com/Lama189/ecommerce-platform/user-service/internal/service/user"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.MustLoad()
	logger := pkglogger.New(cfg.Log.Level, cfg.Log.Format, "user-service")
	slog.SetDefault(logger)

	shutdownTracer, err := tracing.Init(ctx, tracing.Config{
		Enabled:     cfg.Tracing.Enabled,
		Endpoint:    cfg.Tracing.Endpoint,
		ServiceName: "user-service",
		SampleRate:  cfg.Tracing.SampleRate,
	})
	if err != nil {
		logger.Warn("failed to init tracer", slog.Any("error", err))
	}

	pgPool, err := postgres.NewPool(ctx, postgres.Config{
		DSN: cfg.Postgres.URL,
	})
	if err != nil {
		logger.Error("failed to init postgres", slog.Any("error", err))
		os.Exit(1)
	}
	defer pgPool.Close()

	if err := postgres.RunMigrations(ctx, pgPool); err != nil {
		logger.Error("failed to apply migrations", slog.Any("error", err))
		os.Exit(1)
	}

	jwtSvc, err := jwt.NewService(cfg.JWT.PrivateKeyPath, cfg.JWT.PublicKeyPath, cfg.JWT.AccessTTL)
	if err != nil {
		logger.Error("failed to init jwt service", slog.Any("error", err))
		os.Exit(1)
	}

	userRepo := postgres.NewUserRepository(pgPool)
	userService := user.NewService(userRepo, logger.With("component", "user_service"))
	authService := auth.NewService(userRepo, jwtSvc, logger.With("component", "auth_service"))

	authHandler := deliveryHTTP.NewAuthHandler(userService, authService)
	userHandler := deliveryHTTP.NewUserHandler(userService)
	jwksHandler := deliveryHTTP.NewJWKSHandler(jwtSvc)

	router := deliveryHTTP.NewRouter(authHandler, userHandler, jwksHandler, jwtSvc, pgPool)

	httpServer := &http.Server{
		Addr:              cfg.HTTP.Port,
		Handler:           otelhttp.NewHandler(router, "user-service"),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("starting HTTP server", slog.String("port", cfg.HTTP.Port))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	logger.Info("shutting down server")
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

	logger.Info("server exited properly")
}
