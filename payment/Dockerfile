# Используем официальный образ Go как базовый
FROM golang:1.24-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /build

# Копируем tools и payment
COPY tools/ /build/tools/
COPY payment/ /build/payment/

# Переходим в директорию payment
WORKDIR /build/payment

# Скачиваем все зависимости
RUN cd /build/tools && go mod download
RUN go mod download

# Собираем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -o /build/payment/main ./cmd/api

# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder /build/payment/main /main
COPY --from=builder /build/payment/.env /.env

# Открываем порт 50051
EXPOSE 50051

# Запускаем приложение
CMD ["/main"] 