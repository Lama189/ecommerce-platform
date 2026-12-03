#!/bin/sh
set -e

NAMESPACE="ecommerce"
ENV_FILE="${1:-.env.docker}"

if [ -f "$ENV_FILE" ]; then
  set -a
  . "./$ENV_FILE"
  set +a
fi

kubectl create namespace "$NAMESPACE" --dry-run=client -o yaml | kubectl apply -f -

create_pg_secret() {
  NAME="$1"
  DB="$2"
  USER="$3"
  PASS="$4"
  kubectl -n "$NAMESPACE" create secret generic "$NAME" \
    --from-literal=POSTGRES_DB="$DB" \
    --from-literal=POSTGRES_USER="$USER" \
    --from-literal=POSTGRES_PASSWORD="$PASS" \
    --dry-run=client -o yaml | kubectl apply -f -
}

create_pg_secret "postgres-user-credentials"    "${USER_DB:-user_service}"       "${USER_DB_USER:-postgres}"    "${USER_DB_PASSWORD:-postgres}"
create_pg_secret "postgres-product-credentials" "${PRODUCT_DB:-product_service}" "${PRODUCT_DB_USER:-postgres}" "${PRODUCT_DB_PASSWORD:-postgres}"
create_pg_secret "postgres-payment-credentials" "${PAYMENT_DB:-payment_service}" "${PAYMENT_DB_USER:-postgres}" "${PAYMENT_DB_PASSWORD:-postgres}"
create_pg_secret "postgres-order-credentials"   "${ORDER_DB:-order_service}"     "${ORDER_DB_USER:-postgres}"   "${ORDER_DB_PASSWORD:-postgres}"

kubectl -n "$NAMESPACE" create secret generic rabbitmq-credentials \
  --from-literal=RABBITMQ_USER="${RABBITMQ_USER:-guest}" \
  --from-literal=RABBITMQ_PASSWORD="${RABBITMQ_PASSWORD:-guest}" \
  --dry-run=client -o yaml | kubectl apply -f -

if [ -f "keys/private.pem" ] && [ -f "keys/public.pem" ]; then
  kubectl -n "$NAMESPACE" create secret generic user-jwt-keys \
    --from-file=private.pem=keys/private.pem \
    --from-file=public.pem=keys/public.pem \
    --dry-run=client -o yaml | kubectl apply -f -
fi

echo "Kubernetes secrets synced in namespace $NAMESPACE"
