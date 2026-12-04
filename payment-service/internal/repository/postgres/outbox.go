package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/pkg/tracing"
	"github.com/google/uuid"
)

type OutboxRepository struct {
	db DB
}

func NewOutboxRepository(db DB) *OutboxRepository {
	return &OutboxRepository{db: db}
}

func (r *OutboxRepository) Record(ctx context.Context, event *domain.Event) error {
	const query = `
		INSERT INTO outbox_events (id, aggregate_type, aggregate_id, event_type, payload, trace_context, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}
	if len(event.TraceContext) == 0 {
		event.TraceContext = tracing.MarshalTraceContext(ctx)
	}

	var traceCtx any
	if len(event.TraceContext) > 0 {
		traceCtx = event.TraceContext
	}

	if _, err := r.db.Exec(ctx, query,
		event.ID,
		string(event.AggregateType),
		event.AggregateID,
		string(event.EventType),
		event.Payload,
		traceCtx,
		event.CreatedAt,
	); err != nil {
		return fmt.Errorf("record outbox event: %w", mapError(err))
	}
	return nil
}

func (r *OutboxRepository) ClaimUnprocessed(ctx context.Context, limit int, lockDuration time.Duration, workerID string) ([]*domain.Event, error) {
	const query = `
		WITH available AS (
			SELECT id
			FROM outbox_events
			WHERE processed_at IS NULL
			  AND (locked_until IS NULL OR locked_until < $1)
			ORDER BY created_at ASC
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		UPDATE outbox_events
		SET locked_until = $3,
		    locked_by = $4
		FROM available
		WHERE outbox_events.id = available.id
		RETURNING outbox_events.id, outbox_events.aggregate_type, outbox_events.aggregate_id,
		          outbox_events.event_type, outbox_events.payload, outbox_events.trace_context,
		          outbox_events.created_at, outbox_events.processed_at, outbox_events.retry_count
	`
	now := time.Now().UTC()
	lockedUntil := now.Add(lockDuration)

	rows, err := r.db.Query(ctx, query, now, limit, lockedUntil, workerID)
	if err != nil {
		return nil, fmt.Errorf("claim unprocessed outbox events: %w", mapError(err))
	}
	defer rows.Close()

	events := make([]*domain.Event, 0, limit)
	for rows.Next() {
		var e domain.Event
		var aggType, evType string
		if err := rows.Scan(
			&e.ID,
			&aggType,
			&e.AggregateID,
			&evType,
			&e.Payload,
			&e.TraceContext,
			&e.CreatedAt,
			&e.ProcessedAt,
			&e.RetryCount,
		); err != nil {
			return nil, mapError(err)
		}
		e.AggregateType = domain.AggregateType(aggType)
		e.EventType = domain.EventType(evType)
		events = append(events, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return events, nil
}

func (r *OutboxRepository) MarkProcessed(ctx context.Context, id uuid.UUID) error {
	const query = `
		UPDATE outbox_events
		SET processed_at = NOW(), locked_until = NULL, locked_by = NULL
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id)
	return mapError(err)
}

func (r *OutboxRepository) MarkFailed(ctx context.Context, id uuid.UUID, lastError string, maxRetries int) error {
	const query = `
		UPDATE outbox_events
		SET retry_count = retry_count + 1,
		    last_error = $2,
		    locked_until = CASE WHEN retry_count + 1 >= $3 THEN NULL ELSE NOW() + INTERVAL '5 seconds' END,
		    processed_at = CASE WHEN retry_count + 1 >= $3 THEN NOW() ELSE NULL END
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, lastError, maxRetries)
	return mapError(err)
}

func (r *OutboxRepository) DeleteProcessedOlderThan(ctx context.Context, cutoff time.Time) (int64, error) {
	const query = `
		DELETE FROM outbox_events
		WHERE processed_at IS NOT NULL AND processed_at < $1
	`
	tag, err := r.db.Exec(ctx, query, cutoff)
	if err != nil {
		return 0, mapError(err)
	}
	return tag.RowsAffected(), nil
}
