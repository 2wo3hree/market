package kafkamq

import (
	"fmt"
	"log"

	"github.com/confluentinc/confluent-kafka-go/kafka"

	"pubsub/queue"
)

// MQ - обертка над Kafka Producer и Consumer
// Экспортирован для доступа к продвинутым функциям (например, ключи)
type MQ struct {
	Producer  *kafka.Producer               // Отправка сообщений
	Consumer  *kafka.Consumer               // Чтение сообщений
	topicsOut map[string]chan queue.Message // Каналы для каждого топика
	topics    []string                      // Подписанные топики
}

// PartitionOffset - метаданные партиции и offset
type PartitionOffset struct {
	Partition int32
	Offset    kafka.Offset
	Topic     *string
}

// NewKafkaMQ создает новый Kafka MQ клиент
// broker - адрес Kafka брокера (например "localhost:9092")
// groupID - ID consumer group (потребители с одним groupID делят партиции)
func NewKafkaMQ(broker, groupID string) (queue.MessageQueuer, error) {
	// Producer - для отправки сообщений
	p, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": broker,
		// Можно добавить: "acks": "all" для гарантии записи во все реплики
	})
	if err != nil {
		return nil, err
	}

	// Consumer - для чтения сообщений
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":    broker,
		"auto.offset.reset":    "earliest", // Начать с начала если offset не найден ("latest" - только новые)
		"group.id":             groupID,    // Consumer group - потребители с одним ID делят партиции
		"max.poll.interval.ms": 12000,      // Макс время между poll'ами (иначе исключат из группы)
		"session.timeout.ms":   12000,      // Таймаут сессии
		"enable.auto.commit":   false,      // Отключаем авто-коммит, делаем вручную через Ack()
	})
	if err != nil {
		return nil, err
	}

	topicsOut := make(map[string]chan queue.Message)

	// Горутина для чтения сообщений из всех подписанных топиков
	go func() {
		for {
			var msg *kafka.Message
			msg, err = c.ReadMessage(-1) // -1 = блокирующее чтение
			if err != nil {
				// Ошибки (например, переподключение) отправляем во все каналы
				for _, ch := range topicsOut {
					ch <- queue.Message{Err: err}
				}
				log.Println(err)
				continue
			}
			// Отправляем сообщение в соответствующий канал топика
			topicName := *msg.TopicPartition.Topic
			if ch, exists := topicsOut[topicName]; exists {
				ch <- queue.Message{
					Topic: topicName,
					Data:  msg.Value,
					// TopicPartition содержит партицию и offset для коммита
					Identity: msg.TopicPartition,
				}
			}
		}
	}()

	return &MQ{
		Producer:  p,
		Consumer:  c,
		topicsOut: topicsOut,
	}, nil
}

// Publish отправляет сообщение в топик
// PartitionAny - Kafka сам выберет партицию (можно указать конкретную или использовать ключ)
func (k *MQ) Publish(topic string, message []byte) error {
	msg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny, // Kafka выберет партицию автоматически
			// Можно указать ключ для гарантии порядка:
			// Key: []byte("user-123") - все сообщения с этим ключом в одну партицию
		},
		Value: message,
	}
	return k.Producer.Produce(msg, nil)
}

// PublishWithKey отправляет сообщение с ключом (для упорядочивания)
// Сообщения с одним ключом попадают в одну партицию и обрабатываются по порядку
func (k *MQ) PublishWithKey(topic string, key []byte, message []byte) error {
	msg := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Key:   key, // Ключ определяет партицию (hash(key) % partitions)
		Value: message,
	}
	return k.Producer.Produce(msg, nil)
}

// Subscribe подписывается на топик и возвращает канал для получения сообщений
// Можно подписаться на несколько топиков - каждый будет иметь свой канал
func (k *MQ) Subscribe(topic string) (<-chan queue.Message, error) {
	k.topics = append(k.topics, topic)
	// Подписываемся на все топики (можно добавить несколько)
	err := k.Consumer.SubscribeTopics(k.topics, nil)
	if err != nil {
		return nil, err
	}
	out := make(chan queue.Message)
	k.topicsOut[topic] = out

	return out, nil
}

// Ack подтверждает обработку сообщения (коммитит offset)
// Важно! Без Ack при перезапуске consumer получит те же сообщения снова
// Это обеспечивает at-least-once delivery гарантию
func (k *MQ) Ack(msg *queue.Message) error {
	var err error
	if v, ok := msg.Identity.(kafka.TopicPartition); ok {
		// Коммитим offset - сообщаем Kafka что сообщение обработано
		_, err = k.Consumer.CommitOffsets([]kafka.TopicPartition{v})
		return err
	}

	return fmt.Errorf("invalid identity type %T", msg.Identity)
}

// GetProducer возвращает прямой доступ к Producer (для продвинутых случаев, например ключи)
func (k *MQ) GetProducer() *kafka.Producer {
	return k.Producer
}

func (k *MQ) Close() error {
	k.Producer.Close()
	return k.Consumer.Close()
}
