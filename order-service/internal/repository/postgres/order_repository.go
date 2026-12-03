package postgres

import (
	"context"
	"errors"

	"github.com/Lama189/ecommerce-platform/order-service/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type OrderRepository struct {
	db DB
}

func NewOrderRepository(db DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, o *domain.Order) error {
	const orderQuery = `
		INSERT INTO orders (user_id, status, total_amount, currency, failure_reason)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, orderQuery,
		o.UserID,
		string(o.Status),
		o.TotalAmount,
		o.Currency,
		o.FailureReason,
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return mapError(err)
	}

	const itemQuery = `
		INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	for i := range o.Items {
		o.Items[i].OrderID = o.ID
		if err := r.db.QueryRow(ctx, itemQuery,
			o.ID,
			o.Items[i].ProductID,
			o.Items[i].ProductName,
			o.Items[i].Quantity,
			o.Items[i].UnitPrice,
		).Scan(&o.Items[i].ID); err != nil {
			return mapError(err)
		}
	}

	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	const query = `
		SELECT id, user_id, status, total_amount, currency, failure_reason, created_at, updated_at
		FROM orders
		WHERE id = $1
	`
	o, err := r.scanOrder(ctx, query, id)
	if err != nil {
		return nil, err
	}
	items, err := r.getItems(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	o.Items = items
	return o, nil
}

func (r *OrderRepository) GetByIDAndUserID(ctx context.Context, id uuid.UUID, userID int64) (*domain.Order, error) {
	const query = `
		SELECT id, user_id, status, total_amount, currency, failure_reason, created_at, updated_at
		FROM orders
		WHERE id = $1 AND user_id = $2
	`
	o, err := r.scanOrder(ctx, query, id, userID)
	if err != nil {
		return nil, err
	}
	items, err := r.getItems(ctx, o.ID)
	if err != nil {
		return nil, err
	}
	o.Items = items
	return o, nil
}

func (r *OrderRepository) ListByUserID(ctx context.Context, userID int64, limit, offset int) ([]*domain.Order, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM orders WHERE user_id = $1`
	var total int64
	if err := r.db.QueryRow(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	const listQuery = `
		SELECT id, user_id, status, total_amount, currency, failure_reason, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC, id ASC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(ctx, listQuery, userID, limit, offset)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	orders := make([]*domain.Order, 0)
	for rows.Next() {
		var o domain.Order
		var statusStr string
		if err := rows.Scan(
			&o.ID,
			&o.UserID,
			&statusStr,
			&o.TotalAmount,
			&o.Currency,
			&o.FailureReason,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, 0, mapError(err)
		}
		o.Status = domain.OrderStatus(statusStr)
		orders = append(orders, &o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, mapError(err)
	}

	for _, o := range orders {
		items, err := r.getItems(ctx, o.ID)
		if err != nil {
			return nil, 0, err
		}
		o.Items = items
	}

	return orders, total, nil
}

func (r *OrderRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.OrderStatus, failureReason string) error {
	const query = `
		UPDATE orders
		SET status = $1,
		    failure_reason = $2,
		    updated_at = NOW()
		WHERE id = $3
	`
	tag, err := r.db.Exec(ctx, query, string(status), failureReason, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}

func (r *OrderRepository) scanOrder(ctx context.Context, query string, args ...any) (*domain.Order, error) {
	var o domain.Order
	var statusStr string
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&o.ID,
		&o.UserID,
		&statusStr,
		&o.TotalAmount,
		&o.Currency,
		&o.FailureReason,
		&o.CreatedAt,
		&o.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrOrderNotFound
		}
		return nil, mapError(err)
	}
	o.Status = domain.OrderStatus(statusStr)
	return &o, nil
}

func (r *OrderRepository) getItems(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error) {
	const query = `
		SELECT id, order_id, product_id, product_name, quantity, unit_price
		FROM order_items
		WHERE order_id = $1
		ORDER BY id ASC
	`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	items := make([]domain.OrderItem, 0)
	for rows.Next() {
		var item domain.OrderItem
		if err := rows.Scan(
			&item.ID,
			&item.OrderID,
			&item.ProductID,
			&item.ProductName,
			&item.Quantity,
			&item.UnitPrice,
		); err != nil {
			return nil, mapError(err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return items, nil
}
