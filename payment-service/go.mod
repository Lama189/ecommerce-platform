module github.com/Lama189/ecommerce-platform/payment-service

go 1.26.5

require github.com/google/uuid v1.6.0

replace (
	github.com/Lama189/ecommerce-platform/gen/go => ../gen/go
	github.com/Lama189/ecommerce-platform/pkg => ../pkg
)
