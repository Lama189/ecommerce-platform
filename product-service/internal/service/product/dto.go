package product

import (
	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/google/uuid"
)

type CreateProductRequest struct {
	SKU           string
	Name          string
	Description   string
	Price         int64
	Currency      string
	StockQuantity int32
	IKPU          string
	PackageCode   string
	VATPercent    int32
}

type UpdateProductRequest struct {
	ID          uuid.UUID
	SKU         *string
	Name        *string
	Description *string
	Price       *int64
	Currency    *string
	Active      *bool
	IKPU        *string
	PackageCode *string
	VATPercent  *int32
}

type ProductPageResponse struct {
	Products      []*domain.Product
	Page          int
	Size          int
	TotalElements int64
	TotalPages    int
}
