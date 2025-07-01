// package kafka

// import (
// 	"context"
// 	"encoding/json"
// 	"log"

// 	"github.com/segmentio/kafka-go"
// 	"supplier/internal/kafsup"
// )

// type Consumer struct {
// 	reader  *kafka.Reader
// 	service *service.SupplierService
// }

// func NewConsumer(brokers []string, topic, groupID string, svc *service.SupplierService) *Consumer {
// 	return &Consumer{
// 		reader: kafka.NewReader(kafka.ReaderConfig{
// 			Brokers: brokers,
// 			Topic:   topic,
// 			GroupID: groupID,
// 		}),
// 		service: svc,
// 	}
// }

// func (c *Consumer) Run(ctx context.Context) {
// 	for {
// 		select {
// 		case <-ctx.Done():
// 			return
// 		default:
// 			msg, err := c.reader.ReadMessage(ctx)
// 			if err != nil {
// 				log.Printf("kafka read error: %v", err)
// 				continue
// 			}

// 			var event Event
// 			if err := json.Unmarshal(msg.Value, &event); err != nil {
// 				log.Printf("failed to unmarshal event: %v", err)
// 				continue
// 			}

// 			if err := c.service.HandleEvent(ctx, event); err != nil {
// 				log.Printf("failed to handle event: %v", err)
// 			}
// 		}
// 	}
// }

// func (c *Consumer) Close() error {
// 	return c.reader.Close()
// }