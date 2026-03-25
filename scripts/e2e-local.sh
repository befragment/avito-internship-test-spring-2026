#!/usr/bin/env bash
set -euo pipefail

COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.e2e.yaml}"
BASE_URL="${E2E_BASE_URL:-http://localhost:8080}"

if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
  DC="docker compose"
elif command -v docker-compose >/dev/null 2>&1; then
  DC="docker-compose"
else
  echo "docker compose (or docker-compose) not found" >&2
  exit 1
fi

cleanup() {
  set +e
  $DC -f "$COMPOSE_FILE" down -v --remove-orphans >/dev/null 2>&1 || true
}

trap cleanup EXIT

echo "Starting e2e environment using $COMPOSE_FILE"

# Let compose run the `e2e-tests` container and wait for it to finish.
# In Docker Compose v2 we can stop all services right after tests exit.
if [[ "$DC" == "docker compose" ]]; then
  docker compose -f "$COMPOSE_FILE" up --build --abort-on-container-exit --exit-code-from e2e-tests
else
  # Fallback for legacy `docker-compose`:
  # - run in background
  # - wait until tests container exits
  $DC -f "$COMPOSE_FILE" up -d --build
  echo "Waiting for e2e-tests container to finish..."
  TEST_CID="$(docker ps -aq --filter 'name=avito-e2e-tests' | head -n 1)"
  docker wait "$TEST_CID"
fi

