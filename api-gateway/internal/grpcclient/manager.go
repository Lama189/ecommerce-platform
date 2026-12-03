package grpcclient

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/Lama189/ecommerce-platform/api-gateway/pkg/contextutil"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
)

type Manager struct {
	logger *slog.Logger
	mu     sync.RWMutex
	conns  map[string]*grpc.ClientConn
}

func NewManager(logger *slog.Logger) *Manager {
	if logger == nil {
		logger = slog.Default()
	}
	return &Manager{
		logger: logger,
		conns:  make(map[string]*grpc.ClientConn),
	}
}

func (m *Manager) GetConn(_ context.Context, target string, extraOpts ...grpc.DialOption) (*grpc.ClientConn, error) {
	m.mu.RLock()
	conn, exists := m.conns[target]
	m.mu.RUnlock()
	if exists {
		return conn, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if conn, exists := m.conns[target]; exists {
		return conn, nil
	}

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithChainUnaryInterceptor(
			m.metadataPropagationInterceptor(),
		),
	}
	opts = append(opts, extraOpts...)

	newConn, err := grpc.NewClient(target, opts...)
	if err != nil {
		return nil, fmt.Errorf("create gRPC client for %s: %w", target, err)
	}

	m.conns[target] = newConn
	m.logger.Info("gRPC connection initialized", slog.String("target", target))
	return newConn, nil
}

func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var firstErr error
	for target, conn := range m.conns {
		if err := conn.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(m.conns, target)
	}
	return firstErr
}

func (m *Manager) metadataPropagationInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		md, _ := metadata.FromOutgoingContext(ctx)
		md = md.Copy()

		if reqID := chiMiddleware.GetReqID(ctx); reqID != "" {
			md.Set("x-request-id", reqID)
		}
		if uid, ok := contextutil.UserIDFromContext(ctx); ok {
			md.Set("x-user-id", strconv.FormatInt(uid, 10))
		}

		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
