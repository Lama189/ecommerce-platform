# ecommerce-platform

Scalable e-commerce microservices platform written in Go.

## Architecture

- **`api-gateway`** (`chi`, port `8080`) — HTTP edge gateway, RS256 JWT validation via JWKS, Redis distributed rate limiting, OpenAPI / Swagger UI (`/swagger-ui.html`), gRPC clients and reverse proxy to `user-service`.
- **`user-service`** (PostgreSQL, port `8081`) — registration, Basic auth login, JWT refresh, RBAC (`USER`, `ADMIN`, `SUPER_ADMIN`), public JWKS endpoint (`/.well-known/jwks.json`), seeded `admin` account (`Admin#23`).
- **`product-service`** (PostgreSQL, gRPC `50051` / HTTP metrics `9091`) — product catalog and transactional stock reservations (`ReserveStock`, `ConfirmReservation`, `ReleaseReservation`).
- **`payment-service`** (PostgreSQL + RabbitMQ, gRPC `50052` / HTTP metrics `9092`) — idempotent AMQP command consumer (`payment.charge`, `payment.refund`), double-entry ledger (`GATEWAY_CLEARING` / `MERCHANT_REVENUE`), transactional outbox relay.
- **`order-service`** (PostgreSQL + RabbitMQ, gRPC `50053` / HTTP metrics `9093`) — order management, async Saga orchestrator (gRPC to `product-service`, AMQP commands/replies with `payment-service`), transactional outbox relay to `order-events`.
- **`notification-service`** (RabbitMQ, HTTP metrics `9094`) — consumes `order.confirmed` and `order.cancelled` events with dead-letter exchange (`ecommerce.dlx` / `ecommerce.dlq`).

## Quick Start (Docker Compose)

```bash
./scripts/generate-jwt-keys.sh
cp .env.example .env
docker compose up --build -d
```

- Swagger UI: `http://localhost:8080/swagger-ui.html`
- Prometheus: `http://localhost:9090`
- Grafana: `http://localhost:3000` (`admin` / `admin`)
- RabbitMQ UI: `http://localhost:15672` (`guest` / `guest`)

## Kubernetes

```bash
./scripts/generate-jwt-keys.sh
./scripts/k8s-create-secrets.sh
kubectl apply -f k8s/00-namespace.yaml
kubectl apply -f k8s/databases/ -f k8s/cache/ -f k8s/messaging/
kubectl apply -f k8s/services/ -f k8s/monitoring/ -f k8s/networking/
```

## Development

```bash
for mod in api-gateway user-service product-service payment-service order-service notification-service pkg; do
  (cd "$mod" && go test -race ./...)
done
```
