// package kafka

// import (
// 	"context"
// 	"encoding/json"

// 	"github.com/segmentio/kafka-go"
// )

// type Producer struct {
// 	writer *kafka.Writer
// }

// func NewProducer(brokers []string, topic string) *Producer {
// 	return &Producer{
// 		writer: &kafka.Writer{
// 			Addr:     kafka.TCP(brokers...),
// 			Topic:    topic,
// 			Balancer: &kafka.LeastBytes{},
// 		},
// 	}
// }

// func (p *Producer) SendEvent(ctx context.Context, event interface{}) error {
// 	msg, err := json.Marshal(event)
// 	if err != nil {
// 		return err
// 	}

// 	return p.writer.WriteMessages(ctx, kafka.Message{
// 		Value: msg,
// 	})
// }

// func (p *Producer) Close() error {
// 	return p.writer.Close()
// }