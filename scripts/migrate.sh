#!/bin/sh
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

ENV_FILE="${PROJECT_ROOT}/.env"

if [ ! -f "$ENV_FILE" ]; then
  echo ".env not found at $ENV_FILE"
  exit 1
fi

set -a
. "$ENV_FILE"
set +a

GOOSE_DRIVER="postgres"
POSTGRES_USER="${POSTGRES_USER:-avito-test-2026-user}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-avito-test-2026-pass}"
POSTGRES_HOST="${POSTGRES_HOST:-postgres}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
POSTGRES_DB="${POSTGRES_DB:-avito-test-2026-db}"
POSTGRES_SSLMODE="${POSTGRES_SSLMODE:-disable}"
GOOSE_DBSTRING="${GOOSE_DRIVER}://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=${POSTGRES_SSLMODE}"
echo ${GOOSE_DBSTRING}
MIGRATIONS_DIR="${PROJECT_ROOT}/migrations"

apply_migrations() {
  echo "🚀 Applying migrations from ${MIGRATIONS_DIR}..."
  GOOSE_DRIVER="${GOOSE_DRIVER}" GOOSE_DBSTRING="${GOOSE_DBSTRING}" \
    goose -dir "${MIGRATIONS_DIR}" up
}

rollback_migrations() {
  echo "↩️ Rolling back migrations..."
  GOOSE_DRIVER="${GOOSE_DRIVER}" GOOSE_DBSTRING="${GOOSE_DBSTRING}" \
    goose -dir "${MIGRATIONS_DIR}" down
}

show_status() {
  echo "📋 Migration status in ${MIGRATIONS_DIR}:"
  GOOSE_DRIVER="${GOOSE_DRIVER}" GOOSE_DBSTRING="${GOOSE_DBSTRING}" \
    goose -dir "${MIGRATIONS_DIR}" status
}

apply_test_migrations() {
  echo "Applying test migrations from ${MIGRATIONS_DIR_TEST}..."
  GOOSE_DRIVER="${GOOSE_DRIVER}" GOOSE_DBSTRING="${GOOSE_DBSTRING_TEST}" \
    goose -dir "${MIGRATIONS_DIR}" up
}

case "$1" in
  up)
    apply_migrations
    ;;
  down)
    rollback_migrations
    ;;
  status)
    show_status
    ;;
  *)
    echo "Usage: $0 {up|down|status|test-up}"
    exit 1
    ;;
esac