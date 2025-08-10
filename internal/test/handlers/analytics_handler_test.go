package handlers_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"
	"tiny_url/internal/analytics"
	"tiny_url/internal/handlers"
	"tiny_url/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockInfluxStore struct {
	getURLStatsFunc func(string, *time.Time, *time.Time) (*models.URLStats, error)
}

var _ analytics.InfluxStoreInterface = (*mockInfluxStore)(nil)

func (m *mockInfluxStore) GetURLStats(shortCode string, from, to *time.Time) (*models.URLStats, error) {
	if m.getURLStatsFunc != nil {
		return m.getURLStatsFunc(shortCode, from, to)
	}
	return nil, errors.New("not implemented")
}

func (m *mockInfluxStore) StoreRedirectEvent(event *models.RedirectEvent) error {
	return nil
}

func (m *mockInfluxStore) Close() {
}

func TestNewAnalyticsHandler(t *testing.T) {
	store := &mockInfluxStore{}
	handler := handlers.NewAnalyticsHandler(store)

	assert.NotNil(t, handler)
}

func TestAnalyticsHandler_GetURLStats(t *testing.T) {
	expectedStats := &models.URLStats{
		ShortCode:     "abc123",
		TotalClicks:   1000,
		UniqueClicks:  800,
		ClicksByDay:   map[string]int64{"2024-01-01": 100, "2024-01-02": 150},
		TopReferers:   map[string]int64{"https://google.com": 500},
		TopUserAgents: map[string]int64{"Chrome": 600},
		CreatedAt:     time.Now(),
		LastClick:     nil,
	}

	store := &mockInfluxStore{
		getURLStatsFunc: func(shortCode string, from, to *time.Time) (*models.URLStats, error) {
			if shortCode == "abc123" {
				return expectedStats, nil
			}
			return nil, errors.New("not found")
		},
	}

	handler := handlers.NewAnalyticsHandler(store)

	app := fiber.New()
	app.Get("/stats/:code", handler.GetURLStats)

	req, _ := http.NewRequest("GET", "/stats/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var stats models.URLStats
	json.NewDecoder(resp.Body).Decode(&stats)

	assert.Equal(t, expectedStats.ShortCode, stats.ShortCode)
	assert.Equal(t, expectedStats.TotalClicks, stats.TotalClicks)
	assert.Equal(t, expectedStats.UniqueClicks, stats.UniqueClicks)
}

func TestAnalyticsHandler_GetURLStats_EmptyCode(t *testing.T) {
	store := &mockInfluxStore{}
	handler := handlers.NewAnalyticsHandler(store)

	app := fiber.New()
	app.Get("/stats/:code", handler.GetURLStats)

	req, _ := http.NewRequest("GET", "/stats/", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestAnalyticsHandler_GetURLStats_WithTimeRange(t *testing.T) {
	expectedStats := &models.URLStats{
		ShortCode:   "abc123",
		TotalClicks: 500,
	}

	var capturedFrom, capturedTo *time.Time

	store := &mockInfluxStore{
		getURLStatsFunc: func(shortCode string, from, to *time.Time) (*models.URLStats, error) {
			capturedFrom = from
			capturedTo = to
			return expectedStats, nil
		},
	}

	handler := handlers.NewAnalyticsHandler(store)

	app := fiber.New()
	app.Get("/stats/:code", handler.GetURLStats)

	fromTime := "2024-01-01T00:00:00Z"
	toTime := "2024-01-02T00:00:00Z"

	req, _ := http.NewRequest("GET", "/stats/abc123?from="+fromTime+"&to="+toTime, nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	assert.NotNil(t, capturedFrom)
	assert.NotNil(t, capturedTo)

	expectedFrom, _ := time.Parse(time.RFC3339, fromTime)
	expectedTo, _ := time.Parse(time.RFC3339, toTime)

	assert.Equal(t, expectedFrom, *capturedFrom)
	assert.Equal(t, expectedTo, *capturedTo)
}

func TestAnalyticsHandler_GetURLStats_InvalidTimeFormat(t *testing.T) {
	store := &mockInfluxStore{
		getURLStatsFunc: func(shortCode string, from, to *time.Time) (*models.URLStats, error) {
			assert.Nil(t, from)
			assert.Nil(t, to)
			return &models.URLStats{ShortCode: shortCode}, nil
		},
	}

	handler := handlers.NewAnalyticsHandler(store)

	app := fiber.New()
	app.Get("/stats/:code", handler.GetURLStats)

	req, _ := http.NewRequest("GET", "/stats/abc123?from=invalid&to=invalid", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestAnalyticsHandler_GetURLStats_StoreError(t *testing.T) {
	store := &mockInfluxStore{
		getURLStatsFunc: func(shortCode string, from, to *time.Time) (*models.URLStats, error) {
			return nil, errors.New("database error")
		},
	}

	handler := handlers.NewAnalyticsHandler(store)

	app := fiber.New()
	app.Get("/stats/:code", handler.GetURLStats)

	req, _ := http.NewRequest("GET", "/stats/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	var response map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&response)

	assert.Equal(t, "Error retrieving statistics", response["error"])
}
