package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type TransactionRepository struct {
	db DB
}

func NewTransactionRepository(db DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

const paymentTxCols = `
	id, order_id, provider, external_id, paydoc_id, amount_tiyin, state,
	create_time_ms, perform_time_ms, cancel_time_ms, cancel_reason,
	fiscal_data, raw_account, note, created_at, updated_at`

func (r *TransactionRepository) Add(ctx context.Context, tx *domain.PaymentTransaction) error {
	fiscalJSON, err := json.Marshal(tx.FiscalData)
	if err != nil {
		return fmt.Errorf("marshal fiscal_data: %w", err)
	}
	accountJSON, err := json.Marshal(tx.RawAccount)
	if err != nil {
		return fmt.Errorf("marshal raw_account: %w", err)
	}
	const q = `
		INSERT INTO payment_transactions (
			id, order_id, provider, external_id, paydoc_id, amount_tiyin, state,
			create_time_ms, perform_time_ms, cancel_time_ms, cancel_reason,
			fiscal_data, raw_account, note, created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
	_, err = r.db.Exec(ctx, q,
		tx.ID, tx.OrderID, string(tx.Provider), tx.ExternalID, tx.PaydocID, tx.AmountTiyin, tx.State,
		tx.CreateTimeMs, tx.PerformTimeMs, tx.CancelTimeMs, tx.CancelReason,
		fiscalJSON, accountJSON, tx.Note, tx.CreatedAt, tx.UpdatedAt,
	)
	if err != nil {
		return mapError(err)
	}
	return nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.PaymentTransaction, error) {
	q := `SELECT ` + paymentTxCols + ` FROM payment_transactions WHERE id = $1`
	return r.scanOne(r.db.QueryRow(ctx, q, id))
}

func (r *TransactionRepository) GetByProviderExternalID(ctx context.Context, provider domain.PaymentProvider, externalID string) (*domain.PaymentTransaction, error) {
	q := `SELECT ` + paymentTxCols + ` FROM payment_transactions WHERE provider = $1 AND external_id = $2`
	return r.scanOne(r.db.QueryRow(ctx, q, string(provider), externalID))
}

func (r *TransactionRepository) GetByProviderExternalIDForUpdate(ctx context.Context, provider domain.PaymentProvider, externalID string) (*domain.PaymentTransaction, error) {
	q := `SELECT ` + paymentTxCols + ` FROM payment_transactions WHERE provider = $1 AND external_id = $2 FOR UPDATE`
	return r.scanOne(r.db.QueryRow(ctx, q, string(provider), externalID))
}

func (r *TransactionRepository) HasActiveTransaction(ctx context.Context, orderID uuid.UUID, provider domain.PaymentProvider, minCreateTimeMs int64) (bool, error) {
	const q = `
		SELECT EXISTS(
			SELECT 1 FROM payment_transactions
			WHERE order_id = $1 AND provider = $2 AND state = 1 AND create_time_ms > $3
		)`
	var exists bool
	if err := r.db.QueryRow(ctx, q, orderID, string(provider), minCreateTimeMs).Scan(&exists); err != nil {
		return false, mapError(err)
	}
	return exists, nil
}

func (r *TransactionRepository) ListPaymeByPeriod(ctx context.Context, fromMs, toMs int64) ([]*domain.PaymentTransaction, error) {
	q := `
		SELECT ` + paymentTxCols + `
		FROM payment_transactions
		WHERE provider = 'PAYME' AND create_time_ms >= $1 AND create_time_ms <= $2
		ORDER BY create_time_ms ASC`
	rows, err := r.db.Query(ctx, q, fromMs, toMs)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	var result []*domain.PaymentTransaction
	for rows.Next() {
		tx, err := r.scanRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, tx)
	}
	return result, rows.Err()
}

func (r *TransactionRepository) Update(ctx context.Context, tx *domain.PaymentTransaction) error {
	fiscalJSON, err := json.Marshal(tx.FiscalData)
	if err != nil {
		return fmt.Errorf("marshal fiscal_data: %w", err)
	}
	const q = `
		UPDATE payment_transactions
		SET state = $2, perform_time_ms = $3, cancel_time_ms = $4, cancel_reason = $5,
		    fiscal_data = $6, note = $7, updated_at = $8
		WHERE id = $1`
	_, err = r.db.Exec(ctx, q,
		tx.ID, tx.State, tx.PerformTimeMs, tx.CancelTimeMs, tx.CancelReason,
		fiscalJSON, tx.Note, tx.UpdatedAt,
	)
	if err != nil {
		return mapError(err)
	}
	return nil
}

func (r *TransactionRepository) UpdateFiscalData(ctx context.Context, id uuid.UUID, fiscalData map[string]any) error {
	fiscalJSON, err := json.Marshal(fiscalData)
	if err != nil {
		return fmt.Errorf("marshal fiscal_data: %w", err)
	}
	const q = `UPDATE payment_transactions SET fiscal_data = $2, updated_at = NOW() WHERE id = $1`
	_, err = r.db.Exec(ctx, q, id, fiscalJSON)
	if err != nil {
		return mapError(err)
	}
	return nil
}

func (r *TransactionRepository) GetPaymeKey(ctx context.Context) (*domain.PaymeKey, error) {
	const q = `SELECT id, key_value, env_fingerprint, updated_at FROM payme_keys WHERE id = 1`
	var k domain.PaymeKey
	err := r.db.QueryRow(ctx, q).Scan(&k.ID, &k.KeyValue, &k.EnvFingerprint, &k.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapError(err)
	}
	return &k, nil
}

func (r *TransactionRepository) UpsertPaymeKey(ctx context.Context, k *domain.PaymeKey) error {
	const q = `
		INSERT INTO payme_keys (id, key_value, env_fingerprint, updated_at)
		VALUES (1, $1, $2, $3)
		ON CONFLICT (id) DO UPDATE
		SET key_value = EXCLUDED.key_value,
		    env_fingerprint = EXCLUDED.env_fingerprint,
		    updated_at = EXCLUDED.updated_at`
	_, err := r.db.Exec(ctx, q, k.KeyValue, k.EnvFingerprint, k.UpdatedAt)
	if err != nil {
		return mapError(err)
	}
	return nil
}

func (r *TransactionRepository) scanOne(row pgx.Row) (*domain.PaymentTransaction, error) {
	tx, err := r.scanRow(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return tx, nil
}

func (r *TransactionRepository) scanRow(row pgx.Row) (*domain.PaymentTransaction, error) {
	var tx domain.PaymentTransaction
	var provStr string
	var fiscalBytes, accountBytes []byte
	err := row.Scan(
		&tx.ID, &tx.OrderID, &provStr, &tx.ExternalID, &tx.PaydocID, &tx.AmountTiyin, &tx.State,
		&tx.CreateTimeMs, &tx.PerformTimeMs, &tx.CancelTimeMs, &tx.CancelReason,
		&fiscalBytes, &accountBytes, &tx.Note, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("scan payment transaction: %w", err)
	}
	tx.Provider = domain.PaymentProvider(provStr)
	if len(fiscalBytes) > 0 && string(fiscalBytes) != "null" {
		_ = json.Unmarshal(fiscalBytes, &tx.FiscalData)
	}
	if len(accountBytes) > 0 && string(accountBytes) != "null" {
		_ = json.Unmarshal(accountBytes, &tx.RawAccount)
	}
	return &tx, nil
}
