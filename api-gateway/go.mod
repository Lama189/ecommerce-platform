module github.com/Lama189/ecommerce-platform/api-gateway

go 1.26.5

require github.com/golang-jwt/jwt/v5 v5.2.2

replace (
	github.com/Lama189/ecommerce-platform/gen/go => ../gen/go
	github.com/Lama189/ecommerce-platform/pkg => ../pkg
)
