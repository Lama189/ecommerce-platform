package inventory

import "github.com/google/uuid"

type ReserveItem struct {
	ProductID uuid.UUID
	Quantity  int32
}
