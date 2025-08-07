package analytics

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/models"

	"github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	reader *kafka.Reader
	store  *InfluxStore
}

func NewKafkaConsumer(cfg *config.Config, store *InfluxStore) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: cfg.KafkaBrokers,
		Topic:   cfg.KafkaTopic,
		GroupID: "analytics-processor-debug",

		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: 1000,
		StartOffset:    kafka.FirstOffset, // Cambiar a FirstOffset para pruebas
	})

	return &KafkaConsumer{
		reader: reader,
		store:  store,
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	log.Println("🔥 Starting analytics consumer...")

	for {
		select {
		case <-ctx.Done():
			log.Println("📊 Analytics consumer stopped")
			return
		default:
			message, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("Error reading from Kafka: %v", err)
				time.Sleep(5 * time.Second)
				continue
			}

			log.Printf("📊 Received Kafka message: %s", string(message.Value))

			var event models.RedirectEvent
			if err := json.Unmarshal(message.Value, &event); err != nil {
				log.Printf("Error unmarshaling event: %v", err)
				continue
			}

			log.Printf("📊 Processing event for short_code: %s, IP: %s", event.ShortCode, event.IP)

			if err := c.store.StoreRedirectEvent(&event); err != nil {
				log.Printf("❌ Error storing event in InfluxDB: %v", err)
				continue
			}

			log.Printf("✅ Successfully stored event for short_code: %s", event.ShortCode)
		}
	}
}

func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
