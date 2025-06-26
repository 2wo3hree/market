# Используем официальный образ Go как базовый
FROM golang:1.24-alpine as builder

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /dist/httpapi

# Копируем исходники приложения в рабочую директорию
COPY ./ ./

# Скачиваем все зависимости
RUN cd ./httpapi && go mod tidy

# Собираем приложение
RUN cd ./httpapi/cmd/api && go build -o /dist/main

RUN cp ./httpapi/.env /dist/.env


# Начинаем новую стадию сборки на основе минимального образа
FROM alpine:latest

# Добавляем исполняемый файл из первой стадии в корневую директорию контейнера
COPY --from=builder dist/main /main
COPY --from=builder dist/.env /.env

# Открываем порт 8042
EXPOSE 8042

# Запускаем приложение
CMD ["/main"]
