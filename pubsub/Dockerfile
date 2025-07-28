# Используем официальный образ Go как базовый
FROM golang:1.24-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем исходники приложения в рабочую директорию
COPY .. .

# Скачиваем все зависимости
RUN go mod tidy

# Собираем приложение
RUN cd ./cmd/rpubsub && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/main


# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app/main /main
COPY --from=builder app/.env /.env

# Открываем порт 5672
EXPOSE 5673

# Запускаем приложение
CMD ["/main"]