package ledger

import (
	"context"

	"github.com/Lama189/ecommerce-platform/payment-service/internal/domain"
)

type Repository interface {
	BalanceOf(ctx context.Context, account domain.LedgerAccount) (int64, error)
	TotalBalance(ctx context.Context) (int64, error)
}

type Service interface {
	GetBalance(ctx context.Context, account domain.LedgerAccount) (int64, error)
	IsBalanced(ctx context.Context) (bool, error)
}
