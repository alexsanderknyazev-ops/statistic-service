package kafka

import (
	"context"
	"log"
	"time"

	"statistic-service/config"
	"statistic-service/service"

	"github.com/segmentio/kafka-go"
)

var Reader *kafka.Reader

func InitConsumer() error {
	cfg := config.DefaultConsumerConfig()

	Reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		Topic:          cfg.Topic,
		GroupID:        cfg.GroupID,
		MinBytes:       cfg.MinBytes,
		MaxBytes:       cfg.MaxBytes,
		MaxWait:        cfg.MaxWait,
		StartOffset:    kafka.LastOffset,
		CommitInterval: cfg.CommitInterval,
	})

	log.Printf("Kafka consumer initialized for topic: %s", cfg.Topic)
	return nil
}

// ConsumeMessages начинает чтение сообщений
func ConsumeMessages(ctx context.Context) {
	log.Println("Starting to consume messages from Kafka...")

	for {
		select {
		case <-ctx.Done():
			log.Println("Stopping Kafka consumer...")
			return
		default:
			// Читаем сообщение
			msg, err := Reader.FetchMessage(ctx)
			if err != nil {
				if err == context.Canceled {
					return
				}
				log.Printf("Error reading message: %v", err)
				time.Sleep(2 * time.Second)
				continue
			}

			// Получаем строку
			itemName := string(msg.Value)
			log.Printf("Received: %s (Partition: %d, Offset: %d)",
				itemName, msg.Partition, msg.Offset)

			// Обновляем статистику
			err = service.IncrementStatistics(itemName)
			if err != nil {
				log.Printf("Failed to update stats: %v", err)
			}

			// Подтверждаем
			if err := Reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("Failed to commit: %v", err)
			}
		}
	}
}

func Close() error {
	if Reader != nil {
		return Reader.Close()
	}
	return nil
}
