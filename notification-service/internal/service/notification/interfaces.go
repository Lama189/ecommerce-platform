package notification

import (
	"context"

	"github.com/Lama189/ecommerce-platform/notification-service/internal/domain"
)

type Service interface {
	NotifyOrderStatus(ctx context.Context, n domain.OrderNotification) error
}
