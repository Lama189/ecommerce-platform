package worker

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/config"
	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel"
)

const (
	PaymentEventsExchange    = "payment-events"
	OrderSagaRepliesExchange = "order.saga.replies"
)

type OutboxRelay struct {
	conn       *amqp.Connection
	outboxRepo OutboxRepository
	logger     *slog.Logger
	cfg        config.RelayConfig
	workerID   string
}

func NewOutboxRelay(conn *amqp.Connection, outboxRepo OutboxRepository, logger *slog.Logger, cfg config.RelayConfig) *OutboxRelay {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 1 * time.Second
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 50
	}
	if cfg.LockDuration <= 0 {
		cfg.LockDuration = 30 * time.Second
	}
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = 5
	}
	if cfg.RetentionDays <= 0 {
		cfg.RetentionDays = 7
	}
	if logger == nil {
		logger = slog.Default()
	}

	workerID, err := os.Hostname()
	if err != nil || workerID == "" {
		workerID = uuid.New().String()
	}

	return &OutboxRelay{
		conn:       conn,
		outboxRepo: outboxRepo,
		logger:     logger,
		cfg:        cfg,
		workerID:   workerID,
	}
}

func (r *OutboxRelay) Start(ctx context.Context) error {
	ch, err := r.conn.Channel()
	if err != nil {
		return fmt.Errorf("open amqp channel for payment outbox relay: %w", err)
	}

	if err := ch.ExchangeDeclare(PaymentEventsExchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s exchange: %w", PaymentEventsExchange, err)
	}

	if err := ch.ExchangeDeclare(OrderSagaRepliesExchange, "topic", true, false, false, false, nil); err != nil {
		_ = ch.Close()
		return fmt.Errorf("declare %s exchange: %w", OrderSagaRepliesExchange, err)
	}

	go func() {
		defer ch.Close()

		ticker := time.NewTicker(r.cfg.PollInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if ch.IsClosed() {
					newCh, err := r.conn.Channel()
					if err != nil {
						r.logger.Error("failed to reopen closed amqp channel", slog.Any("error", err))
						continue
					}
					ch = newCh
				}
				r.processBatch(ctx, ch)
			}
		}
	}()

	go func() {
		cleanupTicker := time.NewTicker(1 * time.Hour)
		defer cleanupTicker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-cleanupTicker.C:
				cutoff := time.Now().UTC().Add(-time.Duration(r.cfg.RetentionDays) * 24 * time.Hour)
				if _, err := r.outboxRepo.DeleteProcessedOlderThan(ctx, cutoff); err != nil {
					r.logger.Error("failed to cleanup processed outbox events", slog.Any("error", err))
				}
			}
		}
	}()

	return nil
}

func (r *OutboxRelay) processBatch(ctx context.Context, ch *amqp.Channel) {
	events, err := r.outboxRepo.ClaimUnprocessed(ctx, r.cfg.BatchSize, r.cfg.LockDuration, r.workerID)
	if err != nil {
		r.logger.Error("failed to claim unprocessed outbox events", slog.Any("error", err))
		return
	}

	for _, ev := range events {
		parentCtx := tracing.UnmarshalTraceContext(ctx, ev.TraceContext)
		if err := r.publishEvent(parentCtx, ch, ev); err != nil {
			r.logger.WarnContext(parentCtx, "failed to publish outbox event", slog.String("event_id", ev.ID.String()), slog.Any("error", err))
			_ = r.outboxRepo.MarkFailed(ctx, ev.ID, err.Error(), r.cfg.MaxRetries)
			continue
		}
		_ = r.outboxRepo.MarkProcessed(ctx, ev.ID)
	}
}

func (r *OutboxRelay) publishEvent(ctx context.Context, ch *amqp.Channel, ev *domain.Event) error {
	pubCtx, span := otel.Tracer("payment-service").Start(ctx, "amqp.publish "+string(ev.EventType))
	defer span.End()

	exchange := PaymentEventsExchange
	if strings.HasPrefix(string(ev.EventType), "saga.reply.") {
		exchange = OrderSagaRepliesExchange
	}

	headers := tracing.InjectAMQPHeaders(pubCtx, nil)
	return ch.PublishWithContext(pubCtx,
		exchange,
		string(ev.EventType),
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    ev.ID.String(),
			Timestamp:    ev.CreatedAt,
			Headers:      headers,
			Body:         ev.Payload,
		},
	)
}
