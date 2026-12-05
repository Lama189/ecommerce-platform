package postgres

import (
	"context"
	"errors"
	"time"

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
	if o.PaymentMethod == "" {
		o.PaymentMethod = domain.PaymentMethodCash
	}
	if o.PaymentStatus == "" {
		o.PaymentStatus = domain.PaymentStatusUnpaid
	}
	const orderQuery = `
		INSERT INTO orders (user_id, status, total_amount, currency, failure_reason, payment_method, payment_status, payment_provider, payment_ref, paid_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, orderQuery,
		o.UserID,
		string(o.Status),
		o.TotalAmount,
		o.Currency,
		o.FailureReason,
		string(o.PaymentMethod),
		string(o.PaymentStatus),
		o.PaymentProvider,
		o.PaymentRef,
		o.PaidAt,
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return mapError(err)
	}

	const itemQuery = `
		INSERT INTO order_items (order_id, product_id, product_name, quantity, unit_price, ikpu, package_code, vat_percent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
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
			o.Items[i].IKPU,
			o.Items[i].PackageCode,
			o.Items[i].VATPercent,
		).Scan(&o.Items[i].ID); err != nil {
			return mapError(err)
		}
	}

	return nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	const query = `
		SELECT id, user_id, status, total_amount, currency, failure_reason,
		       payment_method, payment_status, payment_provider, payment_ref, paid_at,
		       created_at, updated_at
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
		SELECT id, user_id, status, total_amount, currency, failure_reason,
		       payment_method, payment_status, payment_provider, payment_ref, paid_at,
		       created_at, updated_at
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
		SELECT id, user_id, status, total_amount, currency, failure_reason,
		       payment_method, payment_status, payment_provider, payment_ref, paid_at,
		       created_at, updated_at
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
		var statusStr, methodStr, payStatusStr string
		if err := rows.Scan(
			&o.ID,
			&o.UserID,
			&statusStr,
			&o.TotalAmount,
			&o.Currency,
			&o.FailureReason,
			&methodStr,
			&payStatusStr,
			&o.PaymentProvider,
			&o.PaymentRef,
			&o.PaidAt,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, 0, mapError(err)
		}
		o.Status = domain.OrderStatus(statusStr)
		o.PaymentMethod = domain.PaymentMethod(methodStr)
		o.PaymentStatus = domain.PaymentStatus(payStatusStr)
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

func (r *OrderRepository) MarkPaid(ctx context.Context, id uuid.UUID, provider, ref string, paidAt time.Time) error {
	const query = `
		UPDATE orders
		SET payment_status = $1,
		    payment_provider = $2,
		    payment_ref = $3,
		    paid_at = $4,
		    updated_at = NOW()
		WHERE id = $5
	`
	tag, err := r.db.Exec(ctx, query, string(domain.PaymentStatusPaid), provider, ref, paidAt, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrOrderNotFound
	}
	return nil
}

func (r *OrderRepository) MarkRefunded(ctx context.Context, id uuid.UUID) error {
	const query = `
		UPDATE orders
		SET payment_status = $1,
		    updated_at = NOW()
		WHERE id = $2
	`
	tag, err := r.db.Exec(ctx, query, string(domain.PaymentStatusRefunded), id)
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
	var statusStr, methodStr, payStatusStr string
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&o.ID,
		&o.UserID,
		&statusStr,
		&o.TotalAmount,
		&o.Currency,
		&o.FailureReason,
		&methodStr,
		&payStatusStr,
		&o.PaymentProvider,
		&o.PaymentRef,
		&o.PaidAt,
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
	o.PaymentMethod = domain.PaymentMethod(methodStr)
	o.PaymentStatus = domain.PaymentStatus(payStatusStr)
	return &o, nil
}

func (r *OrderRepository) getItems(ctx context.Context, orderID uuid.UUID) ([]domain.OrderItem, error) {
	const query = `
		SELECT id, order_id, product_id, product_name, quantity, unit_price, ikpu, package_code, vat_percent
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
			&item.IKPU,
			&item.PackageCode,
			&item.VATPercent,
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
