#!/bin/bash
echo "👇 опускаем контейнер"
docker-compose down

echo "🐳 Собираем контейнер..."
docker-compose build

echo "🚀 Запускаем проект..."
docker-compose up
