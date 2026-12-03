package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
	"github.com/Lama189/ecommerce-platform/order-service/internal/config"
	deliveryAmqp "github.com/Lama189/ecommerce-platform/order-service/internal/delivery/amqp"
	deliveryGrpc "github.com/Lama189/ecommerce-platform/order-service/internal/delivery/grpc"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/Lama189/ecommerce-platform/order-service/internal/repository/postgres"
	"github.com/Lama189/ecommerce-platform/order-service/internal/service/order"
	"github.com/Lama189/ecommerce-platform/order-service/internal/service/saga"
	"github.com/Lama189/ecommerce-platform/order-service/internal/worker"
	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := config.MustLoad()
	logger := pkglogger.New(cfg.Log.Level, cfg.Log.Format, "order-service")
	slog.SetDefault(logger)

	shutdownTracer, err := tracing.Init(ctx, tracing.Config{
		Enabled:     cfg.Tracing.Enabled,
		Endpoint:    cfg.Tracing.Endpoint,
		ServiceName: "order-service",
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

	amqpConn, err := amqp.Dial(cfg.RabbitMQ.URL)
	if err != nil {
		logger.Error("failed to connect to rabbitmq", slog.Any("error", err))
		os.Exit(1)
	}
	defer amqpConn.Close()

	productConn, err := grpc.NewClient(
		cfg.Product.Address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
	if err != nil {
		logger.Error("failed to connect to product-service", slog.Any("error", err))
		os.Exit(1)
	}
	defer productConn.Close()

	productClient := grpcclient.NewProductClient(productv1.NewProductServiceClient(productConn))

	orderRepo := postgres.NewOrderRepository(pgPool)
	outboxRepo := postgres.NewOutboxRepository(pgPool)
	uowManager := postgres.NewUnitOfWorkManager(pgPool)

	sagaOrchestrator := saga.NewOrchestrator(uowManager, productClient, logger.With("component", "saga_orchestrator"))
	orderService := order.NewService(uowManager, orderRepo, productClient, sagaOrchestrator, logger.With("component", "order_service"))

	replyConsumer := deliveryAmqp.NewSagaReplyConsumer(amqpConn, sagaOrchestrator, logger.With("component", "saga_reply_consumer"))
	if err := replyConsumer.Start(ctx); err != nil {
		logger.Error("failed to start saga reply consumer", slog.Any("error", err))
		os.Exit(1)
	}

	outboxRelay := worker.NewOutboxRelay(amqpConn, outboxRepo, logger.With("component", "outbox_relay"), cfg.Relay)
	if err := outboxRelay.Start(ctx); err != nil {
		logger.Error("failed to start outbox relay", slog.Any("error", err))
		os.Exit(1)
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.UnaryInterceptor(deliveryGrpc.UnaryServerInterceptor(logger.With("component", "grpc"))),
	)
	orderHandler := deliveryGrpc.NewOrderGRPCServer(orderService)
	orderv1.RegisterOrderServiceServer(grpcServer, orderHandler)

	lis, err := net.Listen("tcp", cfg.GRPC.Port)
	if err != nil {
		logger.Error("failed to listen gRPC", slog.String("port", cfg.GRPC.Port), slog.Any("error", err))
		os.Exit(1)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		checkCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		w.Header().Set("Content-Type", "application/json")
		if err := pgPool.Ping(checkCtx); err != nil {
			logger.WarnContext(r.Context(), "healthz check failed: postgres", slog.Any("error", err))
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"status":"unhealthy","dependency":"postgres"}`))
			return
		}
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
		logger.Info("starting gRPC server", slog.String("port", cfg.GRPC.Port))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Error("gRPC server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	go func() {
		logger.Info("starting HTTP observability server", slog.String("port", cfg.HTTP.Port))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	<-ctx.Done()

	logger.Info("shutting down servers")
	grpcServer.GracefulStop()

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
