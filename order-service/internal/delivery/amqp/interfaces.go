package amqp

import (
	"context"

	"github.com/Lama189/ecommerce-platform/order-service/internal/service/saga"
	"github.com/google/uuid"
)

type SagaReplyHandler interface {
	HandlePaymentCharged(ctx context.Context, eventID uuid.UUID, reply saga.PaymentReply) error
	HandlePaymentFailed(ctx context.Context, eventID uuid.UUID, reply saga.PaymentReply) error
	HandlePaymentRefunded(ctx context.Context, eventID uuid.UUID, reply saga.PaymentReply) error
}
