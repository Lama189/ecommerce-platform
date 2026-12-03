package saga

import (
	"context"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/order-service/internal/grpcclient"
	"github.com/google/uuid"
)

type ProductClient interface {
	ReserveStock(ctx context.Context, orderID uuid.UUID, items []grpcclient.ReserveItem) error
	ConfirmReservation(ctx context.Context, orderID uuid.UUID) error
	ReleaseReservation(ctx context.Context, orderID uuid.UUID) error
}

type Orchestrator interface {
	Start(ctx context.Context, order *domain.Order) (*domain.Order, error)
	HandlePaymentCharged(ctx context.Context, eventID uuid.UUID, reply PaymentReply) error
	HandlePaymentFailed(ctx context.Context, eventID uuid.UUID, reply PaymentReply) error
	HandlePaymentRefunded(ctx context.Context, eventID uuid.UUID, reply PaymentReply) error
}
