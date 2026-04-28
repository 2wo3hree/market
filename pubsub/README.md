# Gopubsub

## Запуск проекта

```bash
docker-compose up -d
```

## RabbitMQ

Dashboard `http://localhost:15672/`

```bash
go run cmd/rpubsub/main.go
```

## Kafka

### Быстрый старт

1. Запустить Kafka:
```bash
docker-compose up -d kafka
```

2. Producer (отправляет сообщения):
```bash
go run cmd/kafka_producer/main.go orders
```

3. Consumer (читает сообщения):
```bash
go run cmd/kafka_consumer/main.go orders group-1
```

### Примеры использования

**Load balancing** - несколько consumer'ов в одной группе:
```bash
# Терминал 1
go run cmd/kafka_consumer/main.go orders workers

# Терминал 2
go run cmd/kafka_consumer/main.go orders workers
```

**Fan-out** - разные группы получают все сообщения:
```bash
# Группа для аналитики
go run cmd/kafka_consumer/main.go orders analytics

# Группа для уведомлений  
go run cmd/kafka_consumer/main.go orders notifications
```

Подробнее: [KAFKA_GUIDE.md](./KAFKA_GUIDE.md)