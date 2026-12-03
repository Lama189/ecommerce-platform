package postgres

import (
	"context"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
)

type ProcessedEventRepository struct {
	db DB
}

func NewProcessedEventRepository(db DB) *ProcessedEventRepository {
	return &ProcessedEventRepository{db: db}
}

func (r *ProcessedEventRepository) MarkProcessed(ctx context.Context, ev *domain.ProcessedEvent) (bool, error) {
	const query = `
		INSERT INTO processed_events (event_id, event_type, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (event_id) DO NOTHING
	`
	tag, err := r.db.Exec(ctx, query, ev.EventID, ev.EventType, ev.CreatedAt)
	if err != nil {
		return false, mapError(err)
	}
	return tag.RowsAffected() > 0, nil
}
