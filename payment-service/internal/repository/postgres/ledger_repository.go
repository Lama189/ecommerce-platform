package postgres

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
)

type LedgerRepository struct {
	db DB
}

func NewLedgerRepository(db DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) CreateBatch(ctx context.Context, entries []*domain.LedgerEntry) error {
	const query = `
		INSERT INTO ledger_entries (id, transaction_id, payment_id, account, entry_type, amount, currency, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	for _, e := range entries {
		if e.ID == uuid.Nil {
			e.ID = uuid.New()
		}
		if _, err := r.db.Exec(ctx, query,
			e.ID,
			e.TransactionID,
			e.PaymentID,
			string(e.Account),
			string(e.EntryType),
			e.Amount,
			e.Currency,
			e.CreatedAt,
		); err != nil {
			return mapError(err)
		}
	}
	return nil
}

func (r *LedgerRepository) BalanceOf(ctx context.Context, account domain.LedgerAccount) (int64, error) {
	const query = `
		SELECT COALESCE(SUM(CASE WHEN entry_type = 'DEBIT' THEN amount ELSE -amount END), 0)
		FROM ledger_entries
		WHERE account = $1
	`
	var balance int64
	if err := r.db.QueryRow(ctx, query, string(account)).Scan(&balance); err != nil {
		return 0, mapError(err)
	}
	return balance, nil
}

func (r *LedgerRepository) TotalBalance(ctx context.Context) (int64, error) {
	const query = `
		SELECT COALESCE(SUM(CASE WHEN entry_type = 'DEBIT' THEN amount ELSE -amount END), 0)
		FROM ledger_entries
	`
	var balance int64
	if err := r.db.QueryRow(ctx, query).Scan(&balance); err != nil {
		return 0, mapError(err)
	}
	return balance, nil
}
