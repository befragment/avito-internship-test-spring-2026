SERVICE_CMD := ./cmd/service
POSTGRES_CONTAINER_NAME := my-postgres

DOCKER_COMPOSE := docker compose
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  up              - run docker compose up -d --build and apply migrations"
	@echo "  seed            - apply seed data to DB"
	@echo "  e2e             - run local e2e via docker-compose.e2e.yaml"
	@echo "  test-e2e        - run e2e tests in docker (compose down -v, then up --build)"

	@echo "  build           - build HTTP service binary (alias: build-service)"
	@echo "  run             - run HTTP service with go run (alias: run-service)"
	@echo "  test            - run go test ./... -race"
	@echo "  test-nocache    - run go test ./... -count=1"
	@echo "  tcoverage       - generate and open html with test coverage report"
	@echo "  fmt             - run golangci-lint fmt ./..."
	@echo "  lint            - run golangci-lint run"
	@echo "  migrate-create  - create new migration (usage: make migrate-create NAME=migration_name)"
	@echo "  migrate-up      - apply DB migrations in docker container"
	@echo "  migrate-down    - rollback last DB migration in docker container"
	@echo "  migrate-status  - show DB migrations status in docker container"
	@echo "  dc-up           - run docker compose up -d"
	@echo "  dc-down         - run docker compose down"
	@echo "  dc-psql         - run psql in postgres container"
	@echo "  swag            - generate swagger docs"


.PHONY: build build-service
build: build-service
build-service:
	go build -o bin/service $(SERVICE_CMD)

.PHONY: run run-service
run: run-service
run-service:
	go run $(SERVICE_CMD)

.PHONY: test
test:
	go list ./... | sed '/\/tests\/e2e/d' | xargs go test -race

.PHONY: test-nocache
test-nocache:
	go list ./... | sed '/\/tests\/e2e/d' | xargs go test -count=1

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	goose -dir ./migrations create $(NAME) sql

.PHONY: up
up:
	$(DOCKER_COMPOSE) up -d --build
	$(MAKE) migrate-up

.PHONY: migrate-up
migrate-up:
	$(DOCKER_COMPOSE) run --rm -e MIGRATE_CMD=up migrate

.PHONY: migrate-down
migrate-down:
	$(DOCKER_COMPOSE) run --rm -e MIGRATE_CMD=down migrate

.PHONY: migrate-status
migrate-status:
	$(DOCKER_COMPOSE) run --rm -e MIGRATE_CMD=status migrate

.PHONY: seed
seed:
	sh ./scripts/seed.sh

.PHONY: dc-up
dc-up:
	$(DOCKER_COMPOSE) up -d

.PHONY: dc-down
dc-down:
	$(DOCKER_COMPOSE) down

.PHONY: dc-psql
dc-psql:
	sh ./scripts/psql-container.sh

.PHONY: tcoverage
tcoverage:
	# Exclude integration and e2e tests from coverage run.
	go list ./... | sed '/\/tests\/e2e/d' | xargs go test -coverprofile=coverage.out -coverpkg=./...
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	open coverage.html

.PHONY: fmt
fmt:
	golangci-lint fmt ./...

.PHONY: lint
lint:
	golangci-lint run

.PHONY: swag
swag:
	swag init -g cmd/service/main.go -o docs

.PHONY: e2e test-e2e
e2e:
	sh ./scripts/e2e-local.sh

test-e2e:
	$(DOCKER_COMPOSE) -f docker-compose.e2e.yaml down -v
	$(DOCKER_COMPOSE) -f docker-compose.e2e.yaml up --build --abort-on-container-exit --exit-code-from e2e-tests