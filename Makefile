SERVICE_CMD := ./cmd/service
POSTGRES_CONTAINER_NAME := my-postgres

DOCKER_COMPOSE := docker compose
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  up              - run docker compose up -d --build" # TODO: добавить сюда прогон миграций
	@echo "  seed            - apply seed data to DB"

	@echo "  build           - build HTTP service binary (alias: build-service)"
	@echo "  run             - run HTTP service with go run (alias: run-service)"
	@echo "  test            - run go test ./... -race"
	@echo "  test-nocache    - run go test ./... -count=1"
	@echo "  tcoverage       - generate and open html with test coverage report"
	@echo "  fmt             - run golangci-lint fmt ./..."
	@echo "  lint            - run golangci-lint run"
	@echo "  migrate-create  - create new migration (usage: make migrate-create NAME=migration_name)"
	@echo "  migrate-up      - apply DB migrations (scripts/migrate.sh up)"
	@echo "  migrate-down    - rollback last DB migration (scripts/migrate.sh down)"
	@echo "  migrate-status  - show DB migrations status"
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
	go test ./... -race

.PHONY: test-nocache
test-nocache:
	go test ./... -count=1

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=migration_name"; \
		exit 1; \
	fi
	goose -dir ./migrations create $(NAME) sql

.PHONY: migrate-up
migrate-up:
	sh ./scripts/migrate.sh up

.PHONY: migrate-down
migrate-down:
	sh ./scripts/migrate.sh down

.PHONY: migrate-status
migrate-status:
	sh ./scripts/migrate.sh status

.PHONY: seed
seed:
	sh ./scripts/seed.sh

.PHONY: dc-up
dc-up:
	$(DOCKER_COMPOSE) up -d

.PHONY: up
up:
	$(DOCKER_COMPOSE) up -d --build

.PHONY: dc-down
dc-down:
	$(DOCKER_COMPOSE) down

.PHONY: dc-psql
dc-psql:
	sh ./scripts/psql-container.sh

.PHONY: tcoverage
tcoverage:
	go test ./... -coverprofile=coverage.out -coverpkg=./...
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