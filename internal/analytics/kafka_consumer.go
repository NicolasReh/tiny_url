package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/metrics"
	"tiny_url/internal/models"

	"github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	reader *kafka.Reader
	store  *InfluxStore
	dlq    *kafka.Writer
}

func NewKafkaConsumer(cfg *config.Config, store *InfluxStore) *KafkaConsumer {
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
		fetchStart := time.Now()
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			metrics.ObserveKafka("fetch", fetchStart)
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				log.Println("📊 Analytics consumer stopped")
				return
			}
			log.Printf("Error fetching from Kafka: %v", err)
			metrics.IncKafkaError("fetch", err)
			time.Sleep(500 * time.Millisecond)
			continue
		}
		metrics.ObserveKafka("fetch", fetchStart)

		var event models.RedirectEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("Error unmarshaling event: %v", err)
			metrics.IncKafkaError("unmarshal", err)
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
			metrics.IncInfluxError("write", procErr)
			c.commitOrDLQ(ctx, m, procErr)
			continue
		}

		commitStart := time.Now()
		if err := c.reader.CommitMessages(ctx, m); err != nil {
			log.Printf("⚠️ Commit failed: %v", err)
			metrics.IncKafkaError("commit", err)
		}
		metrics.ObserveKafka("commit", commitStart)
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
