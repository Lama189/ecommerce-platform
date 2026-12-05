package postgres

import (
	"context"
	"errors"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type PaymentRepository struct {
	db DB
}

func NewPaymentRepository(db DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) Create(ctx context.Context, p *domain.Payment) error {
	const query = `
		INSERT INTO payments (order_id, amount, currency, status, provider, provider_reference, failure_reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		p.OrderID,
		p.Amount,
		p.Currency,
		string(p.Status),
		string(p.Provider),
		p.ProviderReference,
		p.FailureReason,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return mapError(err)
	}
	return nil
}

func (r *PaymentRepository) GetByOrderID(ctx context.Context, orderID uuid.UUID) (*domain.Payment, error) {
	const query = `
		SELECT id, order_id, amount, currency, status, provider, provider_reference, failure_reason, created_at, updated_at
		FROM payments
		WHERE order_id = $1
	`
	var p domain.Payment
	var statusStr, providerStr string
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&p.ID,
		&p.OrderID,
		&p.Amount,
		&p.Currency,
		&statusStr,
		&providerStr,
		&p.ProviderReference,
		&p.FailureReason,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, mapError(err)
	}
	p.Status = domain.PaymentStatus(statusStr)
	p.Provider = domain.PaymentProvider(providerStr)
	return &p, nil
}

func (r *PaymentRepository) UpdateStatus(ctx context.Context, p *domain.Payment) error {
	const query = `
		UPDATE payments
		SET status = $1,
		    provider = $2,
		    provider_reference = $3,
		    failure_reason = $4,
		    updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`
	err := r.db.QueryRow(ctx, query, string(p.Status), string(p.Provider), p.ProviderReference, p.FailureReason, p.ID).Scan(&p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrPaymentNotFound
		}
		return mapError(err)
	}
	return nil
}
