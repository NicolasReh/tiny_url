package analytics_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"
	"tiny_url/internal/analytics"
	"tiny_url/internal/config"
	"tiny_url/internal/models"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/assert"
)

func TestNewKafkaProducer(t *testing.T) {
	cfg := &config.Config{
		KafkaBrokers: []string{"localhost:9092"},
		KafkaTopic:   "test-topic",
	}

	producer := analytics.NewKafkaProducer(cfg)
	assert.NotNil(t, producer)

	producer.Close()
}

func TestKafkaProducer_SendRedirectEvent(t *testing.T) {
	cfg := &config.Config{
		KafkaBrokers: []string{"localhost:9092"},
		KafkaTopic:   "test-topic",
	}

	producer := analytics.NewKafkaProducer(cfg)
	defer producer.Close()

	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	err := producer.SendRedirectEvent(event)

	assert.Error(t, err)
}

type mockKafkaWriter struct {
	writeMessagesFunc func(context.Context, ...kafka.Message) error
	messages          []kafka.Message
}

func (m *mockKafkaWriter) WriteMessages(ctx context.Context, msgs ...kafka.Message) error {
	m.messages = append(m.messages, msgs...)
	if m.writeMessagesFunc != nil {
		return m.writeMessagesFunc(ctx, msgs...)
	}
	return nil
}

func (m *mockKafkaWriter) Close() error {
	return nil
}

func TestKafkaProducer_SendRedirectEvent_Mock(t *testing.T) {
	mockWriter := &mockKafkaWriter{}

	producer := &analytics.KafkaProducer{}
	producer.SetWriter(mockWriter)

	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	err := producer.SendRedirectEvent(event)
	assert.NoError(t, err)

	assert.Len(t, mockWriter.messages, 1)

	message := mockWriter.messages[0]
	assert.Equal(t, []byte("abc123"), message.Key)
	assert.Equal(t, event.Timestamp, message.Time)

	var decodedEvent models.RedirectEvent
	err = json.Unmarshal(message.Value, &decodedEvent)
	assert.NoError(t, err)

	assert.Equal(t, event.ShortCode, decodedEvent.ShortCode)
	assert.Equal(t, event.UserAgent, decodedEvent.UserAgent)
	assert.Equal(t, event.IP, decodedEvent.IP)
	assert.Equal(t, event.Referer, decodedEvent.Referer)
}

func TestKafkaProducer_SendRedirectEvent_JSONError(t *testing.T) {
	mockWriter := &mockKafkaWriter{}

	producer := &analytics.KafkaProducer{}
	producer.SetWriter(mockWriter)

	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: string([]byte{0xff, 0xfe}),
	}

	err := producer.SendRedirectEvent(event)
	assert.Error(t, err)
}

func TestKafkaProducer_SendRedirectEvent_WriteError(t *testing.T) {
	mockWriter := &mockKafkaWriter{
		writeMessagesFunc: func(ctx context.Context, msgs ...kafka.Message) error {
			return assert.AnError
		},
	}

	producer := &analytics.KafkaProducer{}
	producer.SetWriter(mockWriter)

	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	err := producer.SendRedirectEvent(event)
	assert.Error(t, err)
}
