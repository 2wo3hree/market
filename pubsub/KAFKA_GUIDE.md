# Kafka - Практическое руководство

## Основные концепции

### 1. **Topic** (Топик)
- Логический канал для сообщений (как очередь в RabbitMQ)
- Сообщения хранятся в топике и могут быть прочитаны множеством потребителей
- Пример: `orders`, `payments`, `notifications`

### 2. **Partition** (Партиция)
- Топик делится на партиции для масштабирования
- Каждая партиция - это упорядоченная последовательность сообщений
- Сообщения с одним ключом попадают в одну партицию (гарантия порядка)
- Партиции распределяются между consumer'ами в одной группе

### 3. **Producer** (Продюсер)
- Отправляет сообщения в топик
- Может указать ключ (key) - тогда сообщения с одним ключом попадут в одну партицию
- Может указать партицию явно или использовать `PartitionAny`

### 4. **Consumer** (Потребитель)
- Читает сообщения из топика
- Consumer Group - группа потребителей, которые совместно обрабатывают топик
- Offset - позиция чтения в партиции (какое сообщение уже прочитано)

### 5. **Consumer Group**
- Несколько consumer'ов с одним `group.id` делят партиции между собой
- Если партиций больше чем consumer'ов - некоторые consumer'ы получат несколько партиций
- Если consumer'ов больше - некоторые будут простаивать
- Разные группы получают ВСЕ сообщения независимо (fan-out паттерн)

## Архитектура в проекте

```
┌─────────────┐
│  Producer   │───┐
└─────────────┘   │
                  ├──► Kafka Topic (orders)
┌─────────────┐   │
│  Producer   │───┘
└─────────────┘

                  ├──► Consumer Group 1 (group-1)
                  │   ├── Consumer 1 (партиция 0)
                  │   └── Consumer 2 (партиция 1)
                  │
                  └──► Consumer Group 2 (group-2)
                      └── Consumer 3 (все партиции)
```

## Запуск

### 1. Запустить Kafka
```bash
cd pubsub
docker-compose up -d kafka
```

Проверить что Kafka запустился:
```bash
docker logs kafka
```

### 2. Запустить Producer (в одном терминале)
```bash
go run cmd/kafka_producer/main.go orders
```

### 3. Запустить Consumer (в другом терминале)
```bash
# Один consumer
go run cmd/kafka_consumer/main.go orders group-1

# Еще один consumer в той же группе (load balancing)
go run cmd/kafka_consumer/main.go orders group-1

# Consumer в другой группе (получит все сообщения)
go run cmd/kafka_consumer/main.go orders group-2
```

## Важные настройки Consumer

```go
"auto.offset.reset": "earliest"  // Начать с начала если offset не найден
                                  // "latest" - только новые сообщения
"group.id": "my-group"            // Группа потребителей
"max.poll.interval.ms": 12000     // Макс время между poll'ами
"session.timeout.ms": 12000       // Таймаут сессии
```

## Offset Management

- **Auto Commit** (по умолчанию): Kafka автоматически коммитит offset каждые 5 секунд
- **Manual Commit**: Мы делаем `Ack()` - это коммитит offset вручную
- Если consumer упал до Ack - при перезапуске получит те же сообщения (at-least-once delivery)

## Паттерны использования

### 1. **Load Balancing** (Распределение нагрузки)
Несколько consumer'ов в одной группе делят партиции:
```bash
# Терминал 1
go run cmd/kafka_consumer/main.go orders workers

# Терминал 2  
go run cmd/kafka_consumer/main.go orders workers

# Терминал 3
go run cmd/kafka_consumer/main.go orders workers
```
Каждый получит часть партиций.

### 2. **Fan-out** (Широковещание)
Разные группы получают все сообщения:
```bash
# Группа для аналитики
go run cmd/kafka_consumer/main.go orders analytics-group

# Группа для уведомлений
go run cmd/kafka_consumer/main.go orders notifications-group

# Группа для логирования
go run cmd/kafka_consumer/main.go orders logging-group
```

### 3. **Ordering** (Упорядочивание)
Сообщения с одним ключом попадают в одну партицию и обрабатываются по порядку:
```go
// В producer можно указать ключ
msg := &kafka.Message{
    Key:   []byte("user-123"),  // Все сообщения для user-123 в одну партицию
    Value: message,
}
```

## Отличия от RabbitMQ

| RabbitMQ | Kafka |
|----------|-------|
| Очереди (queues) | Топики (topics) |
| Сообщение удаляется после чтения | Сообщения хранятся (retention) |
| Exchange routing | Партиции по ключу |
| DeliveryTag для Ack | Offset для commit |
| Push модель | Pull модель (poll) |
| Хорошо для задач | Хорошо для событий/логов |

## Полезные команды Kafka CLI

```bash
# Список топиков
docker exec kafka kafka-topics.sh --bootstrap-server localhost:9092 --list

# Создать топик
docker exec kafka kafka-topics.sh --bootstrap-server localhost:9092 --create --topic orders --partitions 3 --replication-factor 1

# Описание топика
docker exec kafka kafka-topics.sh --bootstrap-server localhost:9092 --describe --topic orders

# Консольный producer
docker exec -it kafka kafka-console-producer.sh --bootstrap-server localhost:9092 --topic orders

# Консольный consumer
docker exec -it kafka kafka-console-consumer.sh --bootstrap-server localhost:9092 --topic orders --from-beginning --group my-group
```

## Когда использовать Kafka

✅ **Используй Kafka для:**
- Event streaming (потоки событий)
- Логирование и мониторинг
- Когда нужна история сообщений
- Высокая пропускная способность
- Множество consumer'ов

❌ **Не используй Kafka для:**
- Простые задачи (лучше RabbitMQ)
- Когда нужна гарантия доставки в реальном времени
- Когда не нужна история сообщений

