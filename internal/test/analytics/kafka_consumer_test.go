package analytics_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
	"tiny_url/internal/analytics"
	"tiny_url/internal/config"
	"tiny_url/internal/models"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
)

type mockKafkaReader struct {
	fetchMessageFunc   func(context.Context) (kafka.Message, error)
	commitMessagesFunc func(context.Context, ...kafka.Message) error
	messages           []kafka.Message
	messageIndex       int
}

func (m *mockKafkaReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	if m.fetchMessageFunc != nil {
		return m.fetchMessageFunc(ctx)
	}
	if m.messageIndex < len(m.messages) {
		msg := m.messages[m.messageIndex]
		m.messageIndex++
		return msg, nil
	}
	return kafka.Message{}, context.Canceled
}

func (m *mockKafkaReader) CommitMessages(ctx context.Context, msgs ...kafka.Message) error {
	if m.commitMessagesFunc != nil {
		return m.commitMessagesFunc(ctx, msgs...)
	}
	return nil
}

func (m *mockKafkaReader) Close() error {
	return nil
}

type mockInfluxStoreForConsumer struct {
	storeRedirectEventFunc func(*models.RedirectEvent) error
	events                 []*models.RedirectEvent
}

var _ analytics.InfluxStoreInterface = (*mockInfluxStoreForConsumer)(nil)

func (m *mockInfluxStoreForConsumer) StoreRedirectEvent(event *models.RedirectEvent) error {
	m.events = append(m.events, event)
	if m.storeRedirectEventFunc != nil {
		return m.storeRedirectEventFunc(event)
	}
	return nil
}

func (m *mockInfluxStoreForConsumer) GetURLStats(shortCode string, from, to *time.Time) (*models.URLStats, error) {
	return nil, nil
}

func (m *mockInfluxStoreForConsumer) Close() {
}

func TestNewKafkaConsumer(t *testing.T) {
	cfg := &config.Config{
		KafkaBrokers:  []string{"localhost:9092"},
		KafkaTopic:    "test-topic",
		KafkaGroupID:  "test-group",
		KafkaDLQTopic: "test-dlq",
	}

	store := &mockInfluxStoreForConsumer{}
	consumer := analytics.NewKafkaConsumer(cfg, store)

	assert.NotNil(t, consumer)
	consumer.Close()
}

func TestKafkaConsumer_Start_Success(t *testing.T) {
	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	eventBytes, _ := json.Marshal(event)

	mockReader := &mockKafkaReader{
		messages: []kafka.Message{
			{
				Key:   []byte("abc123"),
				Value: eventBytes,
			},
		},
	}

	store := &mockInfluxStoreForConsumer{}

	consumer := &analytics.KafkaConsumer{}
	consumer.SetReader(mockReader)
	consumer.SetStore(store)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	consumer.Start(ctx)

	assert.Len(t, store.events, 1)
	assert.Equal(t, event.ShortCode, store.events[0].ShortCode)
}

func TestKafkaConsumer_Start_JSONError(t *testing.T) {
	mockReader := &mockKafkaReader{
		messages: []kafka.Message{
			{
				Key:   []byte("abc123"),
				Value: []byte("invalid json"),
			},
		},
	}

	store := &mockInfluxStoreForConsumer{}

	consumer := &analytics.KafkaConsumer{}
	consumer.SetReader(mockReader)
	consumer.SetStore(store)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	consumer.Start(ctx)

	assert.Len(t, store.events, 0)
}

func TestKafkaConsumer_Start_StoreError(t *testing.T) {
	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	eventBytes, _ := json.Marshal(event)

	mockReader := &mockKafkaReader{
		messages: []kafka.Message{
			{
				Key:   []byte("abc123"),
				Value: eventBytes,
			},
		},
	}

	store := &mockInfluxStoreForConsumer{
		storeRedirectEventFunc: func(event *models.RedirectEvent) error {
			return errors.New("influx error")
		},
	}

	consumer := &analytics.KafkaConsumer{}
	consumer.SetReader(mockReader)
	consumer.SetStore(store)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	consumer.Start(ctx)

	assert.Len(t, store.events, 5)
}

func TestKafkaConsumer_Start_FetchError(t *testing.T) {
	mockReader := &mockKafkaReader{
		fetchMessageFunc: func(ctx context.Context) (kafka.Message, error) {
			return kafka.Message{}, errors.New("fetch error")
		},
	}

	store := &mockInfluxStoreForConsumer{}

	consumer := &analytics.KafkaConsumer{}
	consumer.SetReader(mockReader)
	consumer.SetStore(store)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	consumer.Start(ctx)

	assert.Len(t, store.events, 0)
}

func TestKafkaConsumer_Start_CommitError(t *testing.T) {
	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	eventBytes, _ := json.Marshal(event)

	mockReader := &mockKafkaReader{
		messages: []kafka.Message{
			{
				Key:   []byte("abc123"),
				Value: eventBytes,
			},
		},
		commitMessagesFunc: func(ctx context.Context, msgs ...kafka.Message) error {
			return errors.New("commit error")
		},
	}

	store := &mockInfluxStoreForConsumer{}

	consumer := &analytics.KafkaConsumer{}
	consumer.SetReader(mockReader)
	consumer.SetStore(store)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	consumer.Start(ctx)

	assert.Len(t, store.events, 1)
}
