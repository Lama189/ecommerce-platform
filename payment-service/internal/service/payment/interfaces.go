package payment

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
)

type Reader interface {
	GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error)
}

type Service interface {
	ProcessChargeCommand(ctx context.Context, cmd ChargeCommand) (*domain.Payment, error)
	ProcessRefundCommand(ctx context.Context, cmd RefundCommand) (*domain.Payment, error)
	GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error)
}
