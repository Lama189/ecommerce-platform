package amqp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/service/payment"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
)

const (
	DeadLetterExchange       = "ecommerce.dlx"
	DeadLetterQueue          = "ecommerce.dlq"
	OrderCommandsExchange    = "order.commands"
	PaymentSagaCommandsQueue = "payment-saga-commands"
	RoutingKeyChargePayment  = "payment.charge"
	RoutingKeyRefundPayment  = "payment.refund"
)

type OrderCommandConsumer struct {
	conn           *amqp.Connection
	paymentService PaymentService
	logger         *slog.Logger
}

func NewOrderCommandConsumer(conn *amqp.Connection, paymentService PaymentService, logger *slog.Logger) *OrderCommandConsumer {
	if logger == nil {
		logger = slog.Default()
	}
	return &OrderCommandConsumer{
		conn:           conn,
		paymentService: paymentService,
		logger:         logger,
	}
}

func (c *OrderCommandConsumer) Start(ctx context.Context) error {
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

	if err := ch.ExchangeDeclare(OrderCommandsExchange, "direct", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s exchange: %w", OrderCommandsExchange, err)
	}

	q, err := ch.QueueDeclare(PaymentSagaCommandsQueue, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange": DeadLetterExchange,
	})
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s queue: %w", PaymentSagaCommandsQueue, err)
	}

	for _, rk := range []string{RoutingKeyChargePayment, RoutingKeyRefundPayment} {
		if err := ch.QueueBind(q.Name, rk, OrderCommandsExchange, false, nil); err != nil {
			_ = ch.Close()
			return fmt.Errorf("bind queue %s to %s: %w", q.Name, rk, err)
		}
	}

	msgs, err := ch.Consume(q.Name, "payment-saga-consumer", false, false, false, false, nil)
	if err != nil {
		_ = ch.Close()
		return fmt.Errorf("start consume messages: %w", err)
	}

	c.logger.Info("started payment saga command consumer", slog.String("queue", q.Name))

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

func (c *OrderCommandConsumer) handleMessage(ctx context.Context, msg amqp.Delivery) {
	ctx = tracing.ExtractAMQPHeaders(ctx, msg.Headers)
	ctx, span := otel.Tracer("payment-service").Start(ctx, "amqp.consume "+msg.RoutingKey)
	defer span.End()

	switch msg.RoutingKey {
	case RoutingKeyChargePayment:
		var cmd ChargeCommandMessage
		if err := json.Unmarshal(msg.Body, &cmd); err != nil {
			c.logger.WarnContext(ctx, "invalid charge command payload, sending to dlq", slog.Any("error", err))
			_ = msg.Nack(false, false)
			return
		}
		if _, err := c.paymentService.ProcessChargeCommand(ctx, payment.ChargeCommand{
			CommandID: cmd.CommandID,
			SagaID:    cmd.SagaID,
			OrderID:   cmd.OrderID,
			Amount:    cmd.Amount,
			Currency:  cmd.Currency,
		}); err != nil {
			c.logger.ErrorContext(ctx, "failed to process charge command", slog.Any("error", err))
			_ = msg.Nack(false, false)
			return
		}
		_ = msg.Ack(false)

	case RoutingKeyRefundPayment:
		var cmd RefundCommandMessage
		if err := json.Unmarshal(msg.Body, &cmd); err != nil {
			c.logger.WarnContext(ctx, "invalid refund command payload, sending to dlq", slog.Any("error", err))
			_ = msg.Nack(false, false)
			return
		}
		if _, err := c.paymentService.ProcessRefundCommand(ctx, payment.RefundCommand{
			CommandID: cmd.CommandID,
			SagaID:    cmd.SagaID,
			OrderID:   cmd.OrderID,
		}); err != nil {
			c.logger.ErrorContext(ctx, "failed to process refund command", slog.Any("error", err))
			_ = msg.Nack(false, false)
			return
		}
		_ = msg.Ack(false)

	default:
		c.logger.WarnContext(ctx, "unhandled routing key, sending to dlq", slog.String("routing_key", msg.RoutingKey))
		_ = msg.Nack(false, false)
	}
}
