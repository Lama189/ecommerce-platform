package grpcclient

import (
	"context"
	"time"

	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
	"google.golang.org/grpc"
)

type PaymentClient struct {
	client  paymentv1.PaymentServiceClient
	timeout time.Duration
}

func NewPaymentClient(conn *grpc.ClientConn, timeout time.Duration) *PaymentClient {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &PaymentClient{
		client:  paymentv1.NewPaymentServiceClient(conn),
		timeout: timeout,
	}
}

func (c *PaymentClient) GetPaymentByOrderID(ctx context.Context, req *paymentv1.GetPaymentByOrderIDRequest) (*paymentv1.GetPaymentByOrderIDResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.GetPaymentByOrderID(ctx, req)
}

func (c *PaymentClient) GetLedgerBalance(ctx context.Context, req *paymentv1.GetLedgerBalanceRequest) (*paymentv1.GetLedgerBalanceResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.GetLedgerBalance(ctx, req)
}

func (c *PaymentClient) CheckLedgerIntegrity(ctx context.Context, req *paymentv1.CheckLedgerIntegrityRequest) (*paymentv1.CheckLedgerIntegrityResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	return c.client.CheckLedgerIntegrity(ctx, req)
}
