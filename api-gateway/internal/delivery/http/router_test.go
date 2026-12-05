package http

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Lama189/ecommerce-platform/api-gateway/internal/infrastructure/jwt"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/order"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/payment"
	"github.com/Lama189/ecommerce-platform/api-gateway/internal/usecase/product"
	paymentv1 "github.com/Lama189/ecommerce-platform/gen/go/payment/v1"
)

type stubValidator struct{}

func (s *stubValidator) ValidateAccessToken(tok string) (*jwt.UserClaims, error) {
	switch tok {
	case "user-token":
		return &jwt.UserClaims{UserID: 1, Roles: []string{"USER"}}, nil
	case "admin-token":
		return &jwt.UserClaims{UserID: 2, Roles: []string{"ADMIN"}}, nil
	default:
		return nil, jwt.ErrInvalidToken
	}
}

type stubProductUC struct{}

func (s *stubProductUC) ListProducts(context.Context, int32, int32) (*product.ProductPageDTO, error) {
	return &product.ProductPageDTO{Content: []*product.ProductDTO{}, Page: 0, Size: 20}, nil
}
func (s *stubProductUC) GetProduct(context.Context, string) (*product.ProductDTO, error) {
	return &product.ProductDTO{ID: "p1"}, nil
}
func (s *stubProductUC) CreateProduct(context.Context, product.CreateProductInput) (*product.ProductDTO, error) {
	return &product.ProductDTO{ID: "p1"}, nil
}
func (s *stubProductUC) UpdateProduct(context.Context, string, product.UpdateProductInput) (*product.ProductDTO, error) {
	return &product.ProductDTO{ID: "p1"}, nil
}
func (s *stubProductUC) AdjustStock(context.Context, string, int32) (*product.ProductDTO, error) {
	return &product.ProductDTO{ID: "p1"}, nil
}

type stubOrderUC struct{}

func (s *stubOrderUC) CreateOrder(context.Context, int64, []order.OrderItemInput, string) (*order.OrderDTO, error) {
	return &order.OrderDTO{ID: "o1"}, nil
}
func (s *stubOrderUC) GetOrder(context.Context, string, int64) (*order.OrderDTO, error) {
	return &order.OrderDTO{ID: "o1"}, nil
}
func (s *stubOrderUC) ListOrders(context.Context, int64, int32, int32) (*order.OrderPageDTO, error) {
	return &order.OrderPageDTO{Content: []*order.OrderDTO{}}, nil
}

type stubPaymentUC struct{}

func (s *stubPaymentUC) GetByOrderID(context.Context, string) (*payment.PaymentDTO, error) {
	return &payment.PaymentDTO{ID: "pay1"}, nil
}
func (s *stubPaymentUC) GetLedgerBalance(context.Context, paymentv1.LedgerAccount) (*payment.LedgerBalanceDTO, error) {
	return &payment.LedgerBalanceDTO{Account: "GATEWAY_CLEARING", Balance: 0}, nil
}
func (s *stubPaymentUC) CheckLedgerIntegrity(context.Context) (*payment.LedgerIntegrityDTO, error) {
	return &payment.LedgerIntegrityDTO{Balanced: true}, nil
}
func (s *stubPaymentUC) CreateCheckoutLink(context.Context, int64, payment.CheckoutRequestDTO) (*payment.CheckoutResponseDTO, error) {
	return &payment.CheckoutResponseDTO{OrderID: "o1", Provider: "payme", CheckoutURL: "https://checkout.paycom.uz/abc"}, nil
}
func (s *stubPaymentUC) HandlePaymeRPC(context.Context, string, []byte) ([]byte, error) {
	return []byte(`{"id":1,"result":{"allow":true}}`), nil
}
func (s *stubPaymentUC) HandleClickPrepare(context.Context, payment.ClickFormDTO) (*payment.ClickResponseDTO, error) {
	return &payment.ClickResponseDTO{Error: 0, ErrorNote: "Success"}, nil
}
func (s *stubPaymentUC) HandleClickComplete(context.Context, payment.ClickFormDTO) (*payment.ClickResponseDTO, error) {
	return &payment.ClickResponseDTO{Error: 0, ErrorNote: "Success"}, nil
}

type stubLimiter struct {
	remaining int
}

func (s *stubLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	if s.remaining <= 0 {
		return false, nil
	}
	s.remaining--
	return true, nil
}

func TestRateLimitMiddleware(t *testing.T) {
	limiter := &stubLimiter{remaining: 1}
	router := NewRouter(
		NewProductHandler(&stubProductUC{}),
		NewOrderHandler(&stubOrderUC{}),
		NewPaymentHandler(&stubPaymentUC{}),
		&stubValidator{},
		RateLimitConfig{Limiter: limiter, AuthRPS: 1, APIRPS: 1},
		"",
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("first request: got %d, want 200", rec1.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request: got %d, want 429", rec2.Code)
	}
}

func TestGatewayRouter_RBACAndRoutes(t *testing.T) {
	router := NewRouter(
		NewProductHandler(&stubProductUC{}),
		NewOrderHandler(&stubOrderUC{}),
		NewPaymentHandler(&stubPaymentUC{}),
		&stubValidator{},
		RateLimitConfig{},
		"",
		slog.New(slog.NewTextHandler(io.Discard, nil)),
	)

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		body       string
		wantStatus int
	}{
		{"healthz", http.MethodGet, "/healthz", "", "", http.StatusOK},
		{"openapi yaml", http.MethodGet, "/openapi.yaml", "", "", http.StatusOK},
		{"swagger ui", http.MethodGet, "/swagger-ui.html", "", "", http.StatusOK},
		{"products list public", http.MethodGet, "/api/v1/products", "", "", http.StatusOK},
		{"product create unauthorized", http.MethodPost, "/api/v1/products", "", `{"sku":"1"}`, http.StatusUnauthorized},
		{"product create forbidden for USER", http.MethodPost, "/api/v1/products", "user-token", `{"sku":"1"}`, http.StatusForbidden},
		{"product create allowed for ADMIN", http.MethodPost, "/api/v1/products", "admin-token", `{"sku":"1"}`, http.StatusCreated},
		{"order create unauthorized", http.MethodPost, "/api/v1/orders", "", `{"items":[]}`, http.StatusUnauthorized},
		{"order create allowed for USER", http.MethodPost, "/api/v1/orders", "user-token", `{"items":[]}`, http.StatusCreated},
		{"ledger integrity forbidden for USER", http.MethodGet, "/api/v1/admin/ledger/integrity-check", "user-token", "", http.StatusForbidden},
		{"ledger integrity allowed for ADMIN", http.MethodGet, "/api/v1/admin/ledger/integrity-check", "admin-token", "", http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString(tc.body))
			if tc.token != "" {
				req.Header.Set("Authorization", "Bearer "+tc.token)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("got status %d, want %d (body: %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
		})
	}
}
