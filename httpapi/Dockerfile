FROM alpine:latest

WORKDIR /dist/httpapi
#CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api сгенерит бинарник
# Кладём только нужные файлы
COPY api .
COPY .env .
COPY Makefile .
EXPOSE 8080
CMD ["./api"]
