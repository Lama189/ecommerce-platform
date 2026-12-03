package notification

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Lama189/ecommerce-platform/notification-service/internal/domain"
	"github.com/google/uuid"
)

type service struct {
	logger *slog.Logger
}

func NewService(logger *slog.Logger) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{logger: logger}
}

func (s *service) NotifyOrderStatus(ctx context.Context, n domain.OrderNotification) error {
	if n.OrderID == uuid.Nil || n.UserID <= 0 {
		return fmt.Errorf("%w: order_id and user_id are required", domain.ErrInvalidOrderEvent)
	}

	switch n.EventType {
	case domain.OrderEventConfirmed:
		s.logger.InfoContext(ctx, "order confirmation notification dispatched",
			slog.String("order_id", n.OrderID.String()),
			slog.Int64("user_id", n.UserID),
			slog.Int64("total_amount", n.TotalAmount),
			slog.String("currency", n.Currency),
		)
	case domain.OrderEventCancelled:
		s.logger.InfoContext(ctx, "order cancellation notification dispatched",
			slog.String("order_id", n.OrderID.String()),
			slog.Int64("user_id", n.UserID),
			slog.String("reason", n.FailureReason),
		)
	default:
		return fmt.Errorf("%w: unsupported event type %s", domain.ErrInvalidOrderEvent, n.EventType)
	}

	return nil
}
