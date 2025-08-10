package analytics

import (
	"context"
	"encoding/json"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/metrics"
	"tiny_url/internal/models"

	"github.com/segmentio/kafka-go"
)

type KafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(cfg *config.Config) *KafkaProducer {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(cfg.KafkaBrokers...),
		Topic:        cfg.KafkaTopic,
		Balancer:     &kafka.Hash{},
		BatchTimeout: 10 * time.Millisecond,
		BatchSize:    1000,
		RequiredAcks: kafka.RequireAll,
		Compression:  kafka.Snappy,
		Async:        false,
	}

	return &KafkaProducer{
		writer: writer,
	}
}

func (p *KafkaProducer) SendRedirectEvent(event *models.RedirectEvent) error {
	eventBytes, err := json.Marshal(event)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	start := time.Now()
	err = p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(event.ShortCode),
		Value: eventBytes,
		Time:  event.Timestamp,
	})
	metrics.ObserveKafka("produce", start)
	if err != nil {
		metrics.IncKafkaError("produce", err)
	}
	return err
}

func (p *KafkaProducer) Close() error {
	return p.writer.Close()
}
