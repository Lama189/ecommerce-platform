module github.com/Lama189/ecommerce-platform/user-service

go 1.26

require (
	github.com/Lama189/ecommerce-platform/pkg v0.0.0-00010101000000-000000000000
	github.com/go-chi/chi/v5 v5.2.1
	github.com/golang-jwt/jwt/v5 v5.2.2
	github.com/ilyakaznacheev/cleanenv v1.5.0
	github.com/jackc/pgx/v5 v5.7.4
	github.com/pressly/goose/v3 v3.24.2
	github.com/prometheus/client_golang v1.22.0
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.60.0
	golang.org/x/crypto v0.37.0
)

replace github.com/Lama189/ecommerce-platform/pkg => ../pkg
