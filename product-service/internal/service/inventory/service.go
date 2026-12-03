package inventory

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/Lama189/ecommerce-platform/product-service/internal/domain"
	"github.com/Lama189/ecommerce-platform/product-service/internal/uow"
	"github.com/google/uuid"
)

type service struct {
	uowManager uow.Manager
	logger     *slog.Logger
}

func NewService(uowManager uow.Manager, logger *slog.Logger) Service {
	if logger == nil {
		logger = slog.Default()
	}
	return &service{
		uowManager: uowManager,
		logger:     logger,
	}
}

func (s *service) ReserveStock(ctx context.Context, orderID uuid.UUID, items []ReserveItem) ([]*domain.StockReservation, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: reservation items cannot be empty", domain.ErrInvalidInput)
	}
	for _, item := range items {
		if item.Quantity <= 0 {
			return nil, domain.ErrInvalidQuantity
		}
	}

	var result []*domain.StockReservation
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		existing, err := u.Reservations().GetByOrderID(ctx, orderID)
		if err != nil {
			return err
		}
		if len(existing) > 0 {
			result = existing
			return nil
		}

		reservations := make([]*domain.StockReservation, 0, len(items))
		for _, item := range items {
			if err := u.Products().DecrementStock(ctx, item.ProductID, item.Quantity); err != nil {
				return err
			}
			reservations = append(reservations, &domain.StockReservation{
				OrderID:   orderID,
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				Status:    domain.ReservationStatusReserved,
			})
		}

		if err := u.Reservations().CreateBatch(ctx, reservations); err != nil {
			return err
		}
		result = reservations
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "stock reserved", slog.String("order_id", orderID.String()), slog.Int("items", len(result)))
	return result, nil
}

func (s *service) ConfirmReservation(ctx context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error) {
	var result []*domain.StockReservation
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		reservations, err := u.Reservations().GetByOrderID(ctx, orderID)
		if err != nil {
			return err
		}
		if len(reservations) == 0 {
			return domain.ErrReservationNotFound
		}

		if err := u.Reservations().UpdateStatusByOrderID(ctx, orderID, domain.ReservationStatusReserved, domain.ReservationStatusConfirmed); err != nil {
			return err
		}

		for _, res := range reservations {
			if res.Status == domain.ReservationStatusReserved {
				res.Status = domain.ReservationStatusConfirmed
			}
		}
		result = reservations
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "reservation confirmed", slog.String("order_id", orderID.String()))
	return result, nil
}

func (s *service) ReleaseReservation(ctx context.Context, orderID uuid.UUID) ([]*domain.StockReservation, error) {
	var result []*domain.StockReservation
	err := s.uowManager.Do(ctx, func(u uow.UnitOfWork) error {
		reservations, err := u.Reservations().GetByOrderID(ctx, orderID)
		if err != nil {
			return err
		}
		if len(reservations) == 0 {
			return domain.ErrReservationNotFound
		}

		for _, res := range reservations {
			if res.Status == domain.ReservationStatusReserved {
				if err := u.Products().IncrementStock(ctx, res.ProductID, res.Quantity); err != nil {
					return err
				}
				res.Status = domain.ReservationStatusReleased
			}
		}

		if err := u.Reservations().UpdateStatusByOrderID(ctx, orderID, domain.ReservationStatusReserved, domain.ReservationStatusReleased); err != nil {
			return err
		}

		result = reservations
		return nil
	})
	if err != nil {
		return nil, err
	}

	s.logger.InfoContext(ctx, "reservation released", slog.String("order_id", orderID.String()))
	return result, nil
}
