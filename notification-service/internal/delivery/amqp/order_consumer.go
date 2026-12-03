package amqp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/Lama189/ecommerce-platform/notification-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/notification-service/internal/service/notification"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
)

const (
	DeadLetterExchange       = "ecommerce.dlx"
	DeadLetterQueue          = "ecommerce.dlq"
	OrderEventsExchange      = "order-events"
	NotificationEventsQueue  = "notification-order-events"
	RoutingKeyOrderConfirmed = "order.confirmed"
	RoutingKeyOrderCancelled = "order.cancelled"
)

type OrderEventConsumer struct {
	conn    *amqp.Connection
	service notification.Service
	logger  *slog.Logger
}

func NewOrderEventConsumer(conn *amqp.Connection, service notification.Service, logger *slog.Logger) *OrderEventConsumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &OrderEventConsumer{
		conn:    conn,
		service: service,
		logger:  logger,
	}
}

func (c *OrderEventConsumer) Start(ctx context.Context) error {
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

	if err := ch.ExchangeDeclare(OrderEventsExchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s exchange: %w", OrderEventsExchange, err)
	}

	q, err := ch.QueueDeclare(NotificationEventsQueue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": DeadLetterExchange,
	})
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s queue: %w", NotificationEventsQueue, err)
	}

	for _, rk := range []string{RoutingKeyOrderConfirmed, RoutingKeyOrderCancelled} {
		if err := ch.QueueBind(q.Name, rk, OrderEventsExchange, false, nil); err != nil {
			_ = ch.Close()
			return fmt.Errorf("bind queue %s to %s: %w", q.Name, rk, err)
		}
	}

	msgs, err := ch.Consume(q.Name, "notification-order-consumer", false, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("start consume messages: %w", err)
	}

	c.logger.Info("started notification order event consumer", slog.String("queue", q.Name))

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

func (c *OrderEventConsumer) handleMessage(ctx context.Context, msg amqp.Delivery) {
	ctx = tracing.ExtractAMQPHeaders(ctx, msg.Headers)
	ctx, span := otel.Tracer("notification-service").Start(ctx, "amqp.consume "+msg.RoutingKey)
	defer span.End()

	var payload OrderEventMessage
	if err := json.Unmarshal(msg.Body, &payload); err != nil {
		c.logger.WarnContext(ctx, "invalid order event payload, sending to dlq", slog.Any("error", err))
		_ = msg.Nack(false, false)
		return
	}

	err := c.service.NotifyOrderStatus(ctx, domain.OrderNotification{
		OrderID:       payload.OrderID,
		UserID:        payload.UserID,
		EventType:     domain.OrderEventType(msg.RoutingKey),
		Status:        payload.Status,
		TotalAmount:   payload.TotalAmount,
		Currency:      payload.Currency,
		FailureReason: payload.FailureReason,
	})
	if err != nil {
		c.logger.WarnContext(ctx, "failed to dispatch notification, sending to dlq", slog.Any("error", err))
		_ = msg.Nack(false, false)
		return
	}

	_ = msg.Ack(false)
}
