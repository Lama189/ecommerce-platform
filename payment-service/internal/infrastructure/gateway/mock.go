package gateway

import (
	"context"

	"github.com/google/uuid"
)

type ChargeResult struct {
	Approved          bool
	ProviderReference string
	FailureReason     string
}

type Gateway interface {
	Charge(ctx context.Context, amount int64, currency string) ChargeResult
	Refund(ctx context.Context, providerReference string) error
}

type MockGateway struct{}

func NewMockGateway() *MockGateway {
	return &MockGateway{}
}

func (g *MockGateway) Charge(_ context.Context, amount int64, _ string) ChargeResult {
	if amount <= 0 {
		return ChargeResult{
			Approved:      false,
			FailureReason: "amount must be positive",
		}
	}
	return ChargeResult{
		Approved:          true,
		ProviderReference: "mock_" + uuid.NewString(),
	}
}

func (g *MockGateway) Refund(_ context.Context, _ string) error {
	return nil
}
