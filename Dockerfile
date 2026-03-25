FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/service ./cmd/service
RUN GOBIN=/out go install github.com/pressly/goose/v3/cmd/goose@v3.24.3

FROM debian:bookworm-slim

WORKDIR /app

RUN apt-get update && apt-get install -y ca-certificates wget && rm -rf /var/lib/apt/lists/*

COPY --from=builder /out/service /service
COPY --from=builder /out/goose /usr/local/bin/goose
COPY --from=builder /app/migrations /app/migrations
COPY --from=builder /app/scripts/migrate.sh /app/scripts/migrate.sh

USER nobody

CMD ["sh", "-c", "goose -dir /app/migrations postgres \"postgres://${POSTGRES_USER:-avito-test-2026-user}:${POSTGRES_PASSWORD:-avito-test-2026-pass}@${POSTGRES_HOST:-postgres}:${POSTGRES_PORT:-5432}/${POSTGRES_DB:-avito-test-2026-db}?sslmode=${POSTGRES_SSLMODE:-disable}\" up && /service"]