# Используем официальный образ Go как базовый
FROM golang:1.24-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app/catalog

# Копируем исходники приложения в рабочую директорию
COPY . .

# Скачиваем все зависимости
# RUN cd ./catalog && go mod tidy
RUN cd ./supplier && go mod tidy

# Собираем приложение
RUN cd ./supplier/cmd/api && go build -o /app/main

RUN cp ./supplier/.env /app/.env

# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder app/main /main
COPY --from=builder app/.env /.env

# Открываем порт 9500
EXPOSE 9503

# Запускаем приложение
CMD ["/main"]
