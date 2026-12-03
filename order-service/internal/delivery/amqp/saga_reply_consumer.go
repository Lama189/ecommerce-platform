package amqp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/Lama189/ecommerce-platform/order-service/internal/service/saga"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
)

const (
	DeadLetterExchange         = "ecommerce.dlx"
	DeadLetterQueue            = "ecommerce.dlq"
	OrderSagaRepliesExchange   = "order.saga.replies"
	OrderSagaRepliesQueue      = "order-saga-replies"
	RoutingKeyPaymentCharged   = "saga.reply.payment.charged"
	RoutingKeyPaymentFailed    = "saga.reply.payment.failed"
	RoutingKeyPaymentRefunded  = "saga.reply.payment.refunded"
)

type SagaReplyConsumer struct {
	conn    *amqp.Connection
	handler SagaReplyHandler
	logger  *slog.Logger
}

func NewSagaReplyConsumer(conn *amqp.Connection, handler SagaReplyHandler, logger *slog.Logger) *SagaReplyConsumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &SagaReplyConsumer{
		conn:    conn,
		handler: handler,
		logger:  logger,
	}
}

func (c *SagaReplyConsumer) Start(ctx context.Context) error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("open amqp channel: %w", err)
	}

	if err := ch.ExchangeDeclare(DeadLetterExchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s exchange: %w", DeadLetterExchange, err)
	}

	dlq, err := ch.QueueDeclare(DeadLetterQueue, true, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s queue: %w", DeadLetterQueue, err)
	}

	if err := ch.QueueBind(dlq.Name, "#", DeadLetterExchange, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("bind dlq %s: %w", dlq.Name, err)
	}

	if err := ch.ExchangeDeclare(OrderSagaRepliesExchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s exchange: %w", OrderSagaRepliesExchange, err)
	}

	q, err := ch.QueueDeclare(OrderSagaRepliesQueue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": DeadLetterExchange,
	})
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s queue: %w", OrderSagaRepliesQueue, err)
	}

	for _, rk := range []string{RoutingKeyPaymentCharged, RoutingKeyPaymentFailed, RoutingKeyPaymentRefunded} {
		if err := ch.QueueBind(q.Name, rk, OrderSagaRepliesExchange, false, nil); err != nil {
			_ = ch.Close()
			return fmt.Errorf("bind queue %s to %s: %w", q.Name, rk, err)
		}
	}

	msgs, err := ch.Consume(q.Name, "order-saga-reply-consumer", false, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("start consume messages: %w", err)
	}

	c.logger.Info("started order saga reply consumer", slog.String("queue", q.Name))

	go func() {
		defer ch.Close()

		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}
				c.handleMessage(ctx, msg)
			}
		}
	}()

	return nil
}

func (c *SagaReplyConsumer) handleMessage(ctx context.Context, msg amqp.Delivery) {
	ctx = tracing.ExtractAMQPHeaders(ctx, msg.Headers)
	ctx, span := otel.Tracer("order-service").Start(ctx, "amqp.consume "+msg.RoutingKey)
	defer span.End()

	eventID, err := uuid.Parse(msg.MessageId)
	if err != nil || eventID == uuid.Nil {
		eventID = uuid.New()
	}

	var reply saga.PaymentReply
	if err := json.Unmarshal(msg.Body, &reply); err != nil {
		c.logger.WarnContext(ctx, "invalid saga reply payload, sending to dlq", slog.Any("error", err))
		_ = msg.Nack(false, false)
		return
	}

	switch msg.RoutingKey {
	case RoutingKeyPaymentCharged:
		err = c.handler.HandlePaymentCharged(ctx, eventID, reply)
	case RoutingKeyPaymentFailed:
		err = c.handler.HandlePaymentFailed(ctx, eventID, reply)
	case RoutingKeyPaymentRefunded:
		err = c.handler.HandlePaymentRefunded(ctx, eventID, reply)
	default:
		c.logger.WarnContext(ctx, "unhandled routing key, sending to dlq", slog.String("routing_key", msg.RoutingKey))
		_ = msg.Nack(false, false)
		return
	}

	if err != nil {
		c.logger.ErrorContext(ctx, "failed to handle saga reply", slog.String("routing_key", msg.RoutingKey), slog.Any("error", err))
		_ = msg.Nack(false, false)
		return
	}

	_ = msg.Ack(false)
}
