package notification

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/Lama189/ecommerce-platform/notification-service/internal/domain"
	"github.com/google/uuid"
)

func TestNotificationService_NotifyOrderStatus(t *testing.T) {
	svc := NewService(slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx := context.Background()

	err := svc.NotifyOrderStatus(ctx, domain.OrderNotification{
		OrderID:     uuid.New(),
		UserID:      1,
		EventType:   domain.OrderEventConfirmed,
		Status:      "CONFIRMED",
		TotalAmount: 2500,
		Currency:    "USD",
	})
	if err != nil {
		t.Fatalf("NotifyOrderStatus confirmed: %v", err)
	}

	err = svc.NotifyOrderStatus(ctx, domain.OrderNotification{
		OrderID:       uuid.New(),
		UserID:        1,
		EventType:     domain.OrderEventCancelled,
		Status:        "CANCELLED",
		FailureReason: "insufficient stock",
	})
	if err != nil {
		t.Fatalf("NotifyOrderStatus cancelled: %v", err)
	}

	err = svc.NotifyOrderStatus(ctx, domain.OrderNotification{
		OrderID:   uuid.Nil,
		UserID:    1,
		EventType: domain.OrderEventConfirmed,
	})
	if !errors.Is(err, domain.ErrInvalidOrderEvent) {
		t.Fatalf("expected ErrInvalidOrderEvent, got %v", err)
	}
}
