package worker

import (
	"context"
	"time"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
)

type OutboxRepository interface {
	ClaimUnprocessed(ctx context.Context, limit int, lockDuration time.Duration, workerID string) ([]*domain.Event, error)
	MarkProcessed(ctx context.Context, id uuid.UUID) error
	MarkFailed(ctx context.Context, id uuid.UUID, lastError string, maxRetries int) error
	DeleteProcessedOlderThan(ctx context.Context, cutoff time.Time) (int64, error)
}
