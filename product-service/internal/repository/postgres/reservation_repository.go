package postgres

import (
	"context"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

type ReservationRepository struct {
	db DB
}

func NewReservationRepository(db DB) *ReservationRepository {
	return &ReservationRepository{db: db}
}

func (r *ReservationRepository) CreateBatch(ctx context.Context, reservations []*domain.StockReservation) error {
	const query = `
		INSERT INTO stock_reservations (order_id, product_id, quantity, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	for _, res := range reservations {
		if err := r.db.QueryRow(ctx, query,
			res.OrderID,
			res.ProductID,
			res.Quantity,
			string(res.Status),
		).Scan(&res.ID, &res.CreatedAt, &res.UpdatedAt); err != nil {
			return mapError(err)
		}
	}
	return nil
}

func (r *ReservationRepository) GetByOrderID(ctx context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error) {
	const query = `
		SELECT id, order_id, product_id, quantity, status, created_at, updated_at
		FROM stock_reservations
		WHERE order_id = $1
		ORDER BY created_at ASC, product_id ASC
	`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	result := make([]*domain.StockReservation, 0)
	for rows.Next() {
		var res domain.StockReservation
		var statusStr string
		if err := rows.Scan(
			&res.ID,
			&res.OrderID,
			&res.ProductID,
			&res.Quantity,
			&statusStr,
			&res.CreatedAt,
			&res.UpdatedAt,
		); err != nil {
			return nil, mapError(err)
		}
		res.Status = domain.ReservationStatus(statusStr)
		result = append(result, &res)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}

	return result, nil
}

func (r *ReservationRepository) UpdateStatusByOrderID(ctx context.Context, orderID uuid.UUID, from, to domain.ReservationStatus) error {
	const query = `
		UPDATE stock_reservations
		SET status = $1,
		    updated_at = NOW()
		WHERE order_id = $2 AND status = $3
	`
	if _, err := r.db.Exec(ctx, query, string(to), orderID, string(from)); err != nil {
		return mapError(err)
	}
	return nil
}
