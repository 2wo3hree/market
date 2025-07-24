FROM golang:1.24.2-alpine AS builder

WORKDIR /app
COPY ./orders ./orders
COPY  ./tools ./tools

RUN sh -c "cd ./orders && go mod tidy && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api"

FROM alpine:latest

WORKDIR /app/orders
#CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api сгенерит бинарник
# Кладём только нужные файлы

COPY --from=builder /app/orders/api .
#кладем бинарник, не кладем енв файл, ибо будем тащить его из окружения
EXPOSE 9501

CMD ["./api"]
