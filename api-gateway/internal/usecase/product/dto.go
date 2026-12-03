package product

import (
	"time"

	productv1 "github.com/Lama189/ecommerce-platform/gen/go/product/v1"
)

type CreateProductInput struct {
	SKU           string `json:"sku"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Price         int64  `json:"price"`
	Currency      string `json:"currency"`
	StockQuantity int32  `json:"stockQuantity"`
}

type UpdateProductInput struct {
	SKU         *string `json:"sku,omitempty"`
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Price       *int64  `json:"price,omitempty"`
	Currency    *string `json:"currency,omitempty"`
	Active      *bool   `json:"active,omitempty"`
}

type ProductDTO struct {
	ID            string    `json:"id"`
	SKU           string    `json:"sku"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Price         int64     `json:"price"`
	Currency      string    `json:"currency"`
	StockQuantity int32     `json:"stockQuantity"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type ProductPageDTO struct {
	Content       []*ProductDTO `json:"content"`
	Page          int32         `json:"page"`
	Size          int32         `json:"size"`
	TotalElements int64         `json:"totalElements"`
	TotalPages    int32         `json:"totalPages"`
}

func toProductDTO(p *productv1.Product) *ProductDTO {
	return &ProductDTO{
		ID:            p.GetId(),
		SKU:           p.GetSku(),
		Name:          p.GetName(),
		Description:   p.GetDescription(),
		Price:         p.GetPrice(),
		Currency:      p.GetCurrency(),
		StockQuantity: p.GetStockQuantity(),
		Active:        p.GetActive(),
		CreatedAt:     p.GetCreatedAt().AsTime(),
		UpdatedAt:     p.GetUpdatedAt().AsTime(),
	}
}
