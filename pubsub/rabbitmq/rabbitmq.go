package rabbitmq

import (
	"fmt"
	"github.com/streadway/amqp"
	"go_rpc/task4.3.1.1/api_pubsub/queue"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ(conn *amqp.Connection) (queue.MessageQueuer, error) {
	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	return &RabbitMQ{conn: conn, channel: ch}, nil
}

// Publish Отправка сообщения в очередь
func (r *RabbitMQ) Publish(topic string, message []byte) error {
	err := r.channel.Publish(
		topic, // exchange = Имя очереди
		"",    // routing key = Обменник (пустая строка - использование обменника по умолчанию)
		false, // mandatory = Не ждать подтверждения от брокера при отправке сообщения
		false, // immediate = Не сохранять сообщение при перезапуске брокера
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        message,
		})
	return err
}

func (r *RabbitMQ) Subscribe(topic string) (<-chan queue.Message, error) {
	// Объявление очереди
	q, err := r.channel.QueueDeclare(
		topic, // name = Имя очереди
		false, // durable = Долговременность очереди
		false, // delete when unused = Автоматическое удаление очереди при отключении последнего потребителя
		true,  // exclusive = Исключительность очереди (доступ только для текущего соединения)
		false, // no-wait = Не ждать подтверждения от брокера при создании очереди
		nil,   // arguments = Дополнительные аргументы
	)
	if err != nil {
		return nil, err
	}

	if err = r.channel.QueueBind(
		q.Name, // queue name
		"",     // routing key (если вы хотите использовать имя очереди как ключ маршрутизации, замените это на q.Name)
		topic,  // exchange
		false,
		nil,
	); err != nil {
		return nil, err
	}

	// Получение сообщения из очереди
	msgs, err := r.channel.Consume(
		q.Name, // queue
		"",     // consumer
		false,  // auto-ack изменено на false
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		return nil, err
	}

	out := make(chan queue.Message)

	go func() {
		for d := range msgs {
			out <- queue.Message{
				Topic:    topic,
				Data:     d.Body,
				Err:      nil,
				Identity: d.DeliveryTag,
			}
		}
		close(out)
	}()

	return out, nil
}

func (r *RabbitMQ) Ack(msg *queue.Message) error {
	if v, ok := msg.Identity.(uint64); ok {
		return r.channel.Ack(v, false)
	}

	return fmt.Errorf("invalid identity type: %T", msg.Identity)
}

func (r *RabbitMQ) Close() error {
	if err := r.channel.Close(); err != nil {
		return err
	}
	return r.conn.Close()
}

func CreateExchange(conn *amqp.Connection, exchangeName, exchangeType string) error {
	channel, err := conn.Channel()
	if err != nil {
		return err
	}
	defer channel.Close()

	return channel.ExchangeDeclare(
		exchangeName, // name
		exchangeType, // type, например "direct", "fanout", "topic", "headers"
		true,         // durable
		false,        // auto-deleted
		false,        // internal
		false,        // no-wait
		nil,          // arguments
	)
}
