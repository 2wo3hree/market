FROM alpine:latest

WORKDIR /app/catalog
#CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api сгенерит бинарник
# Кладём только нужные файлы
COPY api .
COPY .env .

EXPOSE 9500

CMD ["./api"]
