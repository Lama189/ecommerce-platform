package order

import (
	"time"

	orderv1 "github.com/Lama189/ecommerce-platform/gen/go/order/v1"
)

type OrderItemInput struct {
	ProductID string `json:"productId"`
	Quantity  int32  `json:"quantity"`
}

type OrderItemDTO struct {
	ID          string `json:"id"`
	ProductID   string `json:"productId"`
	ProductName string `json:"productName"`
	Quantity    int32  `json:"quantity"`
	UnitPrice   int64  `json:"unitPrice"`
}

type OrderDTO struct {
	ID            string         `json:"id"`
	UserID        int64          `json:"userId"`
	Status        string         `json:"status"`
	TotalAmount   int64          `json:"totalAmount"`
	Currency      string         `json:"currency"`
	FailureReason string         `json:"failureReason,omitempty"`
	Items         []OrderItemDTO `json:"items"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

type OrderPageDTO struct {
	Content       []*OrderDTO `json:"content"`
	Page          int32       `json:"page"`
	Size          int32       `json:"size"`
	TotalElements int64       `json:"totalElements"`
	TotalPages    int32       `json:"totalPages"`
}

func toOrderDTO(o *orderv1.Order) *OrderDTO {
	items := make([]OrderItemDTO, 0, len(o.GetItems()))
	for _, it := range o.GetItems() {
		items = append(items, OrderItemDTO{
			ID:          it.GetId(),
			ProductID:   it.GetProductId(),
			ProductName: it.GetProductName(),
			Quantity:    it.GetQuantity(),
			UnitPrice:   it.GetUnitPrice(),
		})
	}
	return &OrderDTO{
		ID:            o.GetId(),
		UserID:        o.GetUserId(),
		Status:        o.GetStatus().String(),
		TotalAmount:   o.GetTotalAmount(),
		Currency:      o.GetCurrency(),
		FailureReason: o.GetFailureReason(),
		Items:         items,
		CreatedAt:     o.GetCreatedAt().AsTime(),
		UpdatedAt:     o.GetUpdatedAt().AsTime(),
	}
}
