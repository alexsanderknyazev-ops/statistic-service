# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь код
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o statistic-service 

# Final stage
FROM alpine:latest

# Устанавливаем необходимые пакеты
RUN apk --no-cache add ca-certificates curl postgresql-client

WORKDIR /app

# Копируем бинарник
COPY --from=builder /app/statistic-service .

# Даем права на выполнение
RUN chmod +x statistic-service

EXPOSE 8073

# Health check (если есть эндпоинт /health)
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
  CMD curl -f http://localhost:8073/statistics/health || exit 1

CMD ["./statistic-service"]