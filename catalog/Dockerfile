# Используем официальный образ Go как базовый
FROM golang:1.24-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем исходники приложения в рабочую директорию
COPY ./catalog ./catalog
COPY ./tools ./tools

# Скачиваем все зависимости
RUN cd ./catalog && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go mod tidy

# Собираем приложение
RUN cd ./catalog/cmd/api && go build -o /app/main

RUN cp ./catalog/.env /app/.env


# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app/main /main
COPY --from=builder app/.env /.env

# Открываем порт 9500
EXPOSE 9500

# Запускаем приложение
CMD ["/main"]
