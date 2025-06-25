#!/bin/bash
docker-compose down
echo "🔧 Собираем бинарник..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api ./cmd/api

echo "🐳 Собираем контейнер..."
docker-compose build

echo "🚀 Запускаем проект..."
docker-compose up
