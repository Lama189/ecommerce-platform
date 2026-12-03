package grpc

import (
	"context"
	"log/slog"
	"time"

	pkglogger "github.com/Lama189/ecommerce-platform/pkg/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func UnaryServerInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	if logger == nil {
		logger = slog.Default()
	}

	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		start := time.Now()

		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if vals := md.Get("x-request-id"); len(vals) > 0 && vals[0] != "" {
				ctx = pkglogger.WithRequestID(ctx, vals[0])
			} else if vals := md.Get("x-correlation-id"); len(vals) > 0 && vals[0] != "" {
				ctx = pkglogger.WithRequestID(ctx, vals[0])
			}
		}

		defer func() {
			if r := recover(); r != nil {
				logger.ErrorContext(ctx, "panic recovered in grpc handler",
					slog.String("method", info.FullMethod),
					slog.Any("panic", r),
				)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()

		resp, err = handler(ctx, req)
		duration := time.Since(start)

		if err != nil {
			st, _ := status.FromError(err)
			logger.WarnContext(ctx, "grpc request failed",
				slog.String("method", info.FullMethod),
				slog.String("code", st.Code().String()),
				slog.Duration("duration", duration),
				slog.Any("error", err),
			)
		} else {
			logger.InfoContext(ctx, "grpc request completed",
				slog.String("method", info.FullMethod),
				slog.Duration("duration", duration),
			)
		}

		return resp, err
	}
}
