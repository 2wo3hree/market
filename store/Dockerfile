FROM alpine:latest

# Установим curl для скачивания бинарника
RUN apk add --no-cache curl

# Скачиваем собранный бинарник из GitLab artifacts
# ⚠️ ЗАМЕНИ JOB_ID на ID успешной сборки build-store
RUN curl --location --output /main \
  "https://studentgit.kata.academy/api/v4/projects/4376/jobs/1200857/artifacts/store/cmd/api/store-api"

# Даем права на выполнение
RUN chmod +x /main

# Открываем порт
EXPOSE 9555

# Запускаем приложение
CMD ["/main"]
