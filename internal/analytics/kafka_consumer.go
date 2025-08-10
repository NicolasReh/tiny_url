package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/models"

	"github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	reader *kafka.Reader
	store  InfluxStoreInterface
	dlq    *kafka.Writer
}

func NewKafkaConsumer(cfg *config.Config, store InfluxStoreInterface) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.KafkaBrokers,
		Topic:          cfg.KafkaTopic,
		GroupID:        cfg.KafkaGroupID,
		MinBytes:       10e3,
		MaxBytes:       10e6,
		CommitInterval: 0,
		StartOffset:    kafka.FirstOffset,
	})

	var dlqWriter *kafka.Writer
	if cfg.KafkaDLQTopic != "" {
		dlqWriter = &kafka.Writer{
			Addr:         kafka.TCP(cfg.KafkaBrokers...),
			Topic:        cfg.KafkaDLQTopic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
		}
	}

	return &KafkaConsumer{
		reader: reader,
		store:  store,
		dlq:    dlqWriter,
	}
}

func (c *KafkaConsumer) Start(ctx context.Context) {
	log.Println("🔥 Starting analytics consumer...")

	const (
		maxRetries     = 5
		initialBackoff = 50 * time.Millisecond
	)

	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				log.Println("📊 Analytics consumer stopped")
				return
			}
			log.Printf("Error fetching from Kafka: %v", err)
			time.Sleep(500 * time.Millisecond)
			continue
		}

		var event models.RedirectEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("Error unmarshaling event: %v", err)
			c.commitOrDLQ(ctx, m, err)
			continue
		}

		var procErr error
		backoff := initialBackoff
		for attempt := 0; attempt < maxRetries; attempt++ {
			procErr = c.store.StoreRedirectEvent(&event)
			if procErr == nil {
				break
			}
			time.Sleep(backoff)
			backoff *= 2
			if backoff > 2*time.Second {
				backoff = 2 * time.Second
			}
		}

		if procErr != nil {
			log.Printf("❌ Failed to store event after retries: %v", procErr)
			c.commitOrDLQ(ctx, m, procErr)
			continue
		}

		if err := c.reader.CommitMessages(ctx, m); err != nil {
			log.Printf("⚠️ Commit failed: %v", err)
		}
	}
}

func (c *KafkaConsumer) commitOrDLQ(ctx context.Context, m kafka.Message, cause error) {
	if c.dlq != nil {
		_ = c.dlq.WriteMessages(ctx, kafka.Message{
			Key:   m.Key,
			Value: m.Value,
			Time:  time.Now().UTC(),
		})
	}
	if err := c.reader.CommitMessages(ctx, m); err != nil {
		log.Printf("Commit failed after DLQ: %v", err)
	}
}

func (c *KafkaConsumer) Close() error {
	if c.dlq != nil {
		_ = c.dlq.Close()
	}
	return c.reader.Close()
}

type KafkaReader interface {
	FetchMessage(ctx context.Context) (kafka.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafka.Message) error
	Close() error
}

func (c *KafkaConsumer) SetReader(reader KafkaReader) {
	if r, ok := reader.(*kafka.Reader); ok {
		c.reader = r
	}
}

func (c *KafkaConsumer) SetStore(store InfluxStoreInterface) {
	c.store = store
}
