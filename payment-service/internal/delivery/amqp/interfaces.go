package amqp

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/payment"
)

type PaymentService interface {
	ProcessChargeCommand(ctx context.Context, cmd payment.ChargeCommand) (*domain.Payment, error)
	ProcessRefundCommand(ctx context.Context, cmd payment.RefundCommand) (*domain.Payment, error)
}
