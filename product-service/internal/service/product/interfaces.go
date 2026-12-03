package product

import (
	"context"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, product *domain.Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	List(ctx context.Context, limit, offset int) ([]*domain.Product, int64, error)
	Update(ctx context.Context, product *domain.Product) error
	AdjustStock(ctx context.Context, id uuid.UUID, delta int32) (*domain.Product, error)
}

type Service interface {
	ListProducts(ctx context.Context, page, size int) (*ProductPageResponse, error)
	GetProduct(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	CreateProduct(ctx context.Context, req CreateProductRequest) (*domain.Product, error)
	UpdateProduct(ctx context.Context, req UpdateProductRequest) (*domain.Product, error)
	AdjustStock(ctx context.Context, id uuid.UUID, delta int32) (*domain.Product, error)
}
