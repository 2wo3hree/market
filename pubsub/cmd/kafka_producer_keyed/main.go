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

// Producer с ключами - демонстрирует упорядочивание сообщений
// Сообщения с одним ключом попадают в одну партицию и обрабатываются по порядку
func main() {
	broker := "localhost:9092"
	groupID := "producer-group"

	mq, err := kafkamq.NewKafkaMQ(broker, groupID)
	if err != nil {
		log.Fatalf("Failed to create Kafka MQ: %v", err)
	}
	defer mq.Close()

	// Приводим к конкретному типу для доступа к PublishWithKey
	kafkaMQ, ok := mq.(*kafkamq.MQ)
	if !ok {
		log.Fatalf("Failed to cast to kafkamq.MQ")
	}

	topic := "orders"
	if len(os.Args) > 1 {
		topic = os.Args[1]
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	fmt.Printf("Keyed Producer started. Topic: %s\n", topic)
	fmt.Println("Messages with same key go to same partition (guaranteed ordering)")
	fmt.Println("Press Ctrl+C to stop")

	userIDs := []string{"user-1", "user-2", "user-3"}
	counter := 1
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down producer...")
			return
		case <-ticker.C:
			// Циклически выбираем пользователя
			userID := userIDs[counter%len(userIDs)]
			message := fmt.Sprintf(`{"order_id": %d, "user_id": "%s", "amount": %.2f}`,
				counter, userID, 100.0+float64(counter*10))

			// Отправляем с ключом - все сообщения для user-1 попадут в одну партицию
			err := kafkaMQ.PublishWithKey(topic, []byte(userID), []byte(message))
			if err != nil {
				log.Printf("Failed to publish message: %v", err)
				continue
			}

			fmt.Printf("[%d] Published (key=%s): %s\n", counter, userID, message)
			counter++
		}
	}
}

