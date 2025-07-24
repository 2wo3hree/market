# Используем официальный образ Go как базовый
FROM golang:1.24-alpine AS builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /dist

# Копируем исходники приложения в рабочую директорию
COPY ./httpapi ./httpapi
COPY ./tools ./tools

# Скачиваем все зависимости
RUN cd ./httpapi && go mod tidy

# Собираем приложение
RUN cd ./httpapi/cmd/api && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /dist/main

RUN cp ./httpapi/.env /dist/.env


# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder dist/main /main
COPY --from=builder dist/.env /.env

# Открываем порт 8080
EXPOSE 8080

# Запускаем приложение
CMD ["/main"]