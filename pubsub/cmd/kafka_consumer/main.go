package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"pubsub/kafkamq"
)

// Consumer - читает сообщения из Kafka topic
// Запуск: go run cmd/kafka_consumer/main.go [topic] [groupID]
// Можно запустить несколько consumer с одним groupID - они разделят партиции (load balancing)
// Или с разными groupID - каждый получит все сообщения (fan-out)
func main() {
	broker := "localhost:9092"
	topic := "orders"
	groupID := "consumer-group-1"

	if len(os.Args) > 1 {
		topic = os.Args[1]
	}
	if len(os.Args) > 2 {
		groupID = os.Args[2]
	}

	mq, err := kafkamq.NewKafkaMQ(broker, groupID)
	if err != nil {
		log.Fatalf("Failed to create Kafka MQ: %v", err)
	}
	defer mq.Close()

	msgs, err := mq.Subscribe(topic)
	if err != nil {
		log.Fatalf("Failed to subscribe to topic %s: %v", topic, err)
	}

	fmt.Printf("Consumer started. Group: %s, Topic: %s\n", groupID, topic)
	fmt.Println("Waiting for messages... (Press Ctrl+C to stop)")

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	messageCount := 0
	for {
		select {
		case <-sigChan:
			fmt.Printf("\nShutting down consumer. Processed %d messages\n", messageCount)
			return
		case msg, ok := <-msgs:
			if !ok {
				fmt.Println("Channel closed")
				return
			}
			if msg.Err != nil {
				log.Printf("Error receiving message: %v", msg.Err)
				continue
			}

			messageCount++
			fmt.Printf("[%d] Received from %s: %s\n", messageCount, msg.Topic, string(msg.Data))

			// Подтверждаем обработку сообщения (commit offset)
			// Это важно! Без Ack при перезапуске получим те же сообщения снова
			if err := mq.Ack(&msg); err != nil {
				log.Printf("Failed to ack message: %v", err)
			}
		}
	}
}

