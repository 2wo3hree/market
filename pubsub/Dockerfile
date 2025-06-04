# Используем официальный образ Go как базовый
FROM golang:1.20-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app_mq

# Копируем исходники приложения в рабочую директорию
COPY .. .

COPY ./cmd /usr/local/go/src/go_rpc/task4.3.1.1/api_pubsub/cmd
COPY ./kafkamq /usr/local/go/src/go_rpc/task4.3.1.1/api_pubsub/kafkamq
COPY ./queue /usr/local/go/src/go_rpc/task4.3.1.1/api_pubsub/queue
COPY ./rabbitmq /usr/local/go/src/go_rpc/task4.3.1.1/api_pubsub/rabbitmq

# Скачиваем все зависимости
RUN go mod init test && go mod tidy

# Собираем приложение
RUN cd ./cmd/rpubsub && go build -o main


# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app_mq/cmd/rpubsub/main /main
COPY --from=builder app_mq/.env /.env

# Открываем порт 5672
EXPOSE 5673

# Запускаем приложение
CMD ["/main"]