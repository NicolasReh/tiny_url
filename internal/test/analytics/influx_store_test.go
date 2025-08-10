package analytics_test

import (
	"testing"
	"time"
	"tiny_url/internal/analytics"
	"tiny_url/internal/config"
	"tiny_url/internal/models"

	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
	"github.com/stretchr/testify/assert"
)

func TestNewInfluxStore(t *testing.T) {
	cfg := &config.Config{
		InfluxURL:    "http://localhost:8086",
		InfluxToken:  "test-token",
		InfluxOrg:    "test-org",
		InfluxBucket: "test-bucket",
	}

	store := analytics.NewInfluxStore(cfg)
	assert.NotNil(t, store)

	store.Close()
}

func TestInfluxStore_StoreRedirectEvent(t *testing.T) {
	cfg := &config.Config{
		InfluxURL:    "http://localhost:8086",
		InfluxToken:  "test-token",
		InfluxOrg:    "test-org",
		InfluxBucket: "test-bucket",
	}

	store := analytics.NewInfluxStore(cfg)
	defer store.Close()

	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	err := store.StoreRedirectEvent(event)
	assert.NoError(t, err)
}

func TestInfluxStore_GetURLStats(t *testing.T) {
	cfg := &config.Config{
		InfluxURL:    "http://localhost:8086",
		InfluxToken:  "test-token",
		InfluxOrg:    "test-org",
		InfluxBucket: "test-bucket",
	}

	store := analytics.NewInfluxStore(cfg)
	defer store.Close()

	from := time.Now().Add(-24 * time.Hour)
	to := time.Now()

	stats, err := store.GetURLStats("abc123", &from, &to)

	assert.Error(t, err)
	assert.Nil(t, stats)
}

func TestInfluxStore_GetURLStats_NilTimes(t *testing.T) {
	cfg := &config.Config{
		InfluxURL:    "http://localhost:8086",
		InfluxToken:  "test-token",
		InfluxOrg:    "test-org",
		InfluxBucket: "test-bucket",
	}

	store := analytics.NewInfluxStore(cfg)
	defer store.Close()

	stats, err := store.GetURLStats("abc123", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, stats)
}

type mockWriteAPI struct {
	points []*write.Point
}

func (m *mockWriteAPI) WritePoint(point *write.Point) {
	m.points = append(m.points, point)
}

func (m *mockWriteAPI) WriteRecord(line string) {
}

func (m *mockWriteAPI) Flush() {
}

func (m *mockWriteAPI) Errors() <-chan error {
	return make(chan error)
}

func (m *mockWriteAPI) SetWriteFailedCallback(cb api.WriteFailedCallback) {
}

type mockQueryAPI struct {
	queryFunc func(string) (interface{}, error)
}

func (m *mockQueryAPI) Query(query string) (interface{}, error) {
	if m.queryFunc != nil {
		return m.queryFunc(query)
	}
	return nil, assert.AnError
}

func TestInfluxStore_StoreRedirectEvent_Mock(t *testing.T) {
	mockWrite := &mockWriteAPI{}

	store := &analytics.InfluxStore{}
	store.SetWriteAPI(mockWrite)

	event := &models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: time.Now(),
	}

	err := store.StoreRedirectEvent(event)
	assert.NoError(t, err)
	assert.Len(t, mockWrite.points, 1)
}

func TestInfluxStore_GetURLStats_EmptyShortCode(t *testing.T) {
	cfg := &config.Config{
		InfluxURL:    "http://localhost:8086",
		InfluxToken:  "test-token",
		InfluxOrg:    "test-org",
		InfluxBucket: "test-bucket",
	}

	store := analytics.NewInfluxStore(cfg)
	defer store.Close()

	stats, err := store.GetURLStats("", nil, nil)

	assert.Error(t, err)
	assert.Nil(t, stats)
}
