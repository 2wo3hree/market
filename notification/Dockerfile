# Используем официальный образ Go как базовый
FROM golang:1.20-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app_notify

# Копируем исходники приложения в рабочую директорию
COPY ./ ./

COPY ./cmd /usr/local/go/src/go_rpc/task4.3.1.1/api_notify/cmd
COPY ./config /usr/local/go/src/go_rpc/task4.3.1.1/api_notify/config
COPY ./internal /usr/local/go/src/go_rpc/task4.3.1.1/api_notify/internal
COPY ./logs /usr/local/go/src/go_rpc/task4.3.1.1/api_notify/logs
COPY ./run /usr/local/go/src/go_rpc/task4.3.1.1/api_notify/run


# Скачиваем все зависимости
RUN go mod init test_notify && go mod tidy

# Собираем приложение
RUN cd ./cmd/api_notify && go build -o main


# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app_notify/cmd/api_notify/main /main
COPY --from=builder app_notify/.env /.env

# Открываем порт 9091
EXPOSE 9091

# Запускаем приложение
CMD ["/main"]
