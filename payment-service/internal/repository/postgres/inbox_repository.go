package postgres

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
)

type ProcessedCommandRepository struct {
	db DB
}

func NewProcessedCommandRepository(db DB) *ProcessedCommandRepository {
	return &ProcessedCommandRepository{db: db}
}

func (r *ProcessedCommandRepository) MarkProcessed(ctx context.Context, cmd *domain.ProcessedCommand) (bool, error) {
	const query = `
		INSERT INTO processed_commands (command_id, saga_id, command_name, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (command_id) DO NOTHING
	`
	tag, err := r.db.Exec(ctx, query, cmd.CommandID, cmd.SagaID, cmd.CommandName, cmd.CreatedAt)
	if err != nil {
		return false, mapError(err)
	}
	return tag.RowsAffected() > 0, nil
}
