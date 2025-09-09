# Используем официальный образ Go
FROM golang:1.21 AS builder

WORKDIR /app

# Копируем go.mod/go.sum
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

# Сборка бинарника
RUN go build -o go-gin-api ./cmd/main.go

# Финальный минимальный образ
FROM debian:bullseye-slim

WORKDIR /app

COPY --from=builder /app/go-gin-api .

# Экспонируем порт
EXPOSE 8080

CMD ["./go-gin-api"]
