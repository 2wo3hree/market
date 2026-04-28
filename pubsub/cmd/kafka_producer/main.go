package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pubsub/kafkamq"
)

// Producer - отправляет сообщения в Kafka topic
// Запуск: go run cmd/kafka_producer/main.go
func main() {
	broker := "localhost:9092"
	groupID := "producer-group" // для producer не критично, но нужен для создания consumer

	mq, err := kafkamq.NewKafkaMQ(broker, groupID)
	if err != nil {
		log.Fatalf("Failed to create Kafka MQ: %v", err)
	}
	defer mq.Close()

	topic := "orders"
	if len(os.Args) > 1 {
		topic = os.Args[1]
	}

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	fmt.Printf("Producer started. Publishing to topic: %s\n", topic)
	fmt.Println("Press Ctrl+C to stop")

	counter := 1
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down producer...")
			return
		case <-ticker.C:
			message := fmt.Sprintf(`{"order_id": %d, "user_id": %d, "amount": %.2f, "timestamp": "%s"}`,
				counter,
				counter%10+1,
				100.0+float64(counter*10),
				time.Now().Format(time.RFC3339))

			err := mq.Publish(topic, []byte(message))
			if err != nil {
				log.Printf("Failed to publish message: %v", err)
				continue
			}

			fmt.Printf("[%d] Published: %s\n", counter, message)
			counter++
		}
	}
}

