# Используем официальный образ Go как базовый
FROM golang:1.24-alpine AS builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем исходники приложения в рабочую директорию
COPY ./supplier ./supplier
COPY ./tools ./tools

# Скачиваем все зависимости
RUN cd ./supplier && go mod tidy

# Собираем приложение
RUN cd ./supplier/cmd/api && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /app/main

RUN cp ./supplier/.env /app/.env

# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app/main /main
COPY --from=builder app/.env /.env

# Открываем порт 9542
EXPOSE 9542

# Запускаем приложение
CMD ["/main"]
