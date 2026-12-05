package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ProductRepository struct {
	db DB
}

func NewProductRepository(db DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p *domain.Product) error {
	const query = `
		INSERT INTO products (sku, name, description, price, currency, stock_quantity, active, ikpu, package_code, vat_percent)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		p.SKU,
		p.Name,
		p.Description,
		p.Price,
		p.Currency,
		p.StockQuantity,
		p.Active,
		p.IKPU,
		p.PackageCode,
		p.VATPercent,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		mapped := mapError(err)
		if errors.Is(mapped, domain.ErrConflict) {
			return fmt.Errorf("%w: %v", domain.ErrProductAlreadyExists, mapped)
		}
		return mapped
	}
	return nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	const query = `
		SELECT id, sku, name, description, price, currency, stock_quantity, active, ikpu, package_code, vat_percent, created_at, updated_at
		FROM products
		WHERE id = $1
	`
	p, err := scanProduct(r.db.QueryRow(ctx, query, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrProductNotFound
		}
		return nil, mapError(err)
	}
	return p, nil
}

func (r *ProductRepository) List(ctx context.Context, limit, offset int) ([]*domain.Product, int64, error) {
	const countQuery = `SELECT COUNT(*) FROM products`
	var total int64
	if err := r.db.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	const listQuery = `
		SELECT id, sku, name, description, price, currency, stock_quantity, active, ikpu, package_code, vat_percent, created_at, updated_at
		FROM products
		ORDER BY created_at DESC, id ASC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, listQuery, limit, offset)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	products := make([]*domain.Product, 0)
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			return nil, 0, mapError(err)
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, mapError(err)
	}

	return products, total, nil
}

func (r *ProductRepository) Update(ctx context.Context, p *domain.Product) error {
	const query = `
		UPDATE products
		SET sku = $1,
		    name = $2,
		    description = $3,
		    price = $4,
		    currency = $5,
		    active = $6,
		    ikpu = $7,
		    package_code = $8,
		    vat_percent = $9,
		    updated_at = NOW()
		WHERE id = $10
		RETURNING updated_at
	`
	err := r.db.QueryRow(ctx, query,
		p.SKU,
		p.Name,
		p.Description,
		p.Price,
		p.Currency,
		p.Active,
		p.IKPU,
		p.PackageCode,
		p.VATPercent,
		p.ID,
	).Scan(&p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrProductNotFound
		}
		mapped := mapError(err)
		if errors.Is(mapped, domain.ErrConflict) {
			return fmt.Errorf("%w: %v", domain.ErrProductAlreadyExists, mapped)
		}
		return mapped
	}
	return nil
}

func (r *ProductRepository) AdjustStock(ctx context.Context, id uuid.UUID, delta int32) (*domain.Product, error) {
	const query = `
		UPDATE products
		SET stock_quantity = stock_quantity + $1,
		    updated_at = NOW()
		WHERE id = $2 AND stock_quantity + $1 >= 0
		RETURNING id, sku, name, description, price, currency, stock_quantity, active, ikpu, package_code, vat_percent, created_at, updated_at
	`
	p, err := scanProduct(r.db.QueryRow(ctx, query, delta, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if _, getErr := r.GetByID(ctx, id); getErr != nil {
				return nil, getErr
			}
			return nil, domain.ErrInsufficientStock
		}
		return nil, mapError(err)
	}
	return p, nil
}

func (r *ProductRepository) DecrementStock(ctx context.Context, id uuid.UUID, quantity int32) error {
	const query = `
		UPDATE products
		SET stock_quantity = stock_quantity - $1,
		    updated_at = NOW()
		WHERE id = $2 AND active = TRUE AND stock_quantity >= $1
		RETURNING id
	`
	var updatedID uuid.UUID
	err := r.db.QueryRow(ctx, query, quantity, id).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			p, getErr := r.GetByID(ctx, id)
			if getErr != nil {
				return getErr
			}
			if !p.Active {
				return domain.ErrProductInactive
			}
			return domain.ErrInsufficientStock
		}
		return mapError(err)
	}
	return nil
}

func (r *ProductRepository) IncrementStock(ctx context.Context, id uuid.UUID, quantity int32) error {
	const query = `
		UPDATE products
		SET stock_quantity = stock_quantity + $1,
		    updated_at = NOW()
		WHERE id = $2
	`
	tag, err := r.db.Exec(ctx, query, quantity, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProduct(row rowScanner) (*domain.Product, error) {
	var p domain.Product
	if err := row.Scan(
		&p.ID,
		&p.SKU,
		&p.Name,
		&p.Description,
		&p.Price,
		&p.Currency,
		&p.StockQuantity,
		&p.Active,
		&p.IKPU,
		&p.PackageCode,
		&p.VATPercent,
		&p.CreatedAt,
		&p.UpdatedAt,
	); err != nil {
		return nil, err
	}
	return &p, nil
}
