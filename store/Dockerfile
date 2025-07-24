FROM ubuntu:22.04

# Копируем бинарник
COPY api /main

# Копируем .env файл
COPY .env /.env

# Копируем бинарник
RUN chmod +x /main

EXPOSE 9555

CMD ["/main"]
