# Kafka - Быстрый старт

## 1. Запуск Kafka

```bash
cd pubsub
docker-compose up -d kafka
```

Подожди 10-15 секунд пока Kafka запустится. Проверь логи:
```bash
docker logs kafka
```

## 2. Базовый пример (Producer + Consumer)

**Терминал 1 - Producer:**
```bash
go run cmd/kafka_producer/main.go orders
```

**Терминал 2 - Consumer:**
```bash
go run cmd/kafka_consumer/main.go orders group-1
```

Ты увидишь как сообщения отправляются и принимаются.

## 3. Load Balancing (распределение нагрузки)

Запусти несколько consumer'ов в одной группе - они разделят партиции:

**Терминал 1:**
```bash
go run cmd/kafka_consumer/main.go orders workers
```

**Терминал 2:**
```bash
go run cmd/kafka_consumer/main.go orders workers
```

**Терминал 3:**
```bash
go run cmd/kafka_consumer/main.go orders workers
```

Запусти producer - сообщения распределятся между consumer'ами.

## 4. Fan-out (широковещание)

Разные группы получают ВСЕ сообщения:

**Терминал 1 (аналитика):**
```bash
go run cmd/kafka_consumer/main.go orders analytics
```

**Терминал 2 (уведомления):**
```bash
go run cmd/kafka_consumer/main.go orders notifications
```

Запусти producer - оба consumer'а получат все сообщения.

## 5. Упорядочивание с ключами

**Producer с ключами:**
```bash
go run cmd/kafka_producer_keyed/main.go orders
```

Сообщения с одним ключом (`user-1`, `user-2`, `user-3`) попадут в одну партицию и будут обработаны по порядку.

## Что происходит под капотом

1. **Producer** отправляет сообщения в топик `orders`
2. Kafka распределяет сообщения по партициям (по ключу или round-robin)
3. **Consumer Group** получает партиции - каждый consumer в группе обрабатывает свою часть
4. **Offset** коммитится после `Ack()` - при перезапуске чтение продолжится с последнего offset

## Полезные команды

```bash
# Список топиков
docker exec kafka kafka-topics.sh --bootstrap-server localhost:9092 --list

# Создать топик с 3 партициями
docker exec kafka kafka-topics.sh --bootstrap-server localhost:9092 --create --topic orders --partitions 3 --replication-factor 1

# Описание топика (партиции, offset и т.д.)
docker exec kafka kafka-topics.sh --bootstrap-server localhost:9092 --describe --topic orders

# Консольный consumer (для отладки)
docker exec -it kafka kafka-console-consumer.sh --bootstrap-server localhost:9092 --topic orders --from-beginning
```

## Читай дальше

- [KAFKA_GUIDE.md](./KAFKA_GUIDE.md) - подробное руководство с концепциями
- Код в `kafkamq/kafka.go` - реализация с комментариями

