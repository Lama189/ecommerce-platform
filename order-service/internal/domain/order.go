package domain

import (
	"time"

	"github.com/google/uuid"
)

type OrderStatus string

const (
	OrderStatusCreated       OrderStatus = "CREATED"
	OrderStatusStockReserved OrderStatus = "STOCK_RESERVED"
	OrderStatusPaid          OrderStatus = "PAID"
	OrderStatusConfirmed     OrderStatus = "CONFIRMED"
	OrderStatusCancelled     OrderStatus = "CANCELLED"
)

type Order struct {
	ID            uuid.UUID
	UserID        int64
	Status        OrderStatus
	TotalAmount   int64
	Currency      string
	FailureReason string
	Items         []OrderItem
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type OrderItem struct {
	ID          uuid.UUID
	OrderID     uuid.UUID
	ProductID   uuid.UUID
	ProductName string
	Quantity    int32
	UnitPrice   int64
}
