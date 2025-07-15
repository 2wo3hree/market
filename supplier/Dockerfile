# Используем официальный образ Go как базовый
FROM golang:1.24-alpine AS builder

WORKDIR /app

# First copy go.mod and go.sum to download dependencies
COPY supplier/go.mod supplier/go.sum ./supplier/
COPY tools/go.mod tools/go.sum ./tools/

WORKDIR /app/supplier

# Download dependencies
RUN go mod download

# Now copy the rest of the source code
COPY supplier/ ./
COPY tools/ ../tools/

# Собираем приложение
RUN cd cmd/api && go build -o /app/main
RUN cp .env /app/.env

# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app/main /main
COPY --from=builder app/.env /.env

# Открываем порт 9542
EXPOSE 9542

# Запускаем приложение
CMD ["/main"]