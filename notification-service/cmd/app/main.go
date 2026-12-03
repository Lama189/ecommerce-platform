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

	"github.com/Lama189/ecommerce-platform/notification-service/internal/config"
	deliveryAmqp "github.com/Lama189/ecommerce-platform/notification-service/internal/delivery/amqp"
	"github.com/Lama189/ecommerce-platform/notification-service/internal/service/notification"
	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.MustLoad()
	logger := pkglogger.New(cfg.Log.Level, cfg.Log.Format, "notification-service")
	slog.SetDefault(logger)

	shutdownTracer, err := tracing.Init(ctx, tracing.Config{
		Enabled:     cfg.Tracing.Enabled,
		Endpoint:    cfg.Tracing.Endpoint,
		ServiceName: "notification-service",
		SampleRate:  cfg.Tracing.SampleRate,
	})
	if err != nil {
		logger.Warn("failed to init tracer", slog.Any("error", err))
	}

	amqpConn, err := amqp.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		logger.Error("failed to connect to rabbitmq", slog.Any("error", err))
		os.Exit(1)
	}
	defer amqpConn.Close()

	notificationSvc := notification.NewService(logger.With("component", "notification_service"))
	consumer := deliveryAmqp.NewOrderEventConsumer(amqpConn, notificationSvc, logger.With("component", "order_consumer"))
	if err := consumer.Start(ctx); err != nil {
		logger.Error("failed to start order event consumer", slog.Any("error", err))
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if amqpConn.IsClosed() {
			logger.WarnContext(r.Context(), "healthz check failed: rabbitmq connection closed")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unhealthy","dependency":"rabbitmq"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	httpServer := &http.Server{
		Addr:              cfg.HTTP.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("starting HTTP observability server", slog.String("port", cfg.HTTP.Port))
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
