package integration_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"testing"
	"time"
	"tiny_url/internal/config"
	"tiny_url/internal/database"
	"tiny_url/internal/handlers"
	"tiny_url/internal/middleware"
	"tiny_url/internal/models"
	"tiny_url/internal/repository"
	"tiny_url/internal/service"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockPostgresDB struct {
	urls      map[string]*models.URL
	idCounter int
}

func newMockPostgresDB() *mockPostgresDB {
	return &mockPostgresDB{
		urls:      make(map[string]*models.URL),
		idCounter: 1,
	}
}

func (m *mockPostgresDB) SaveURL(url *models.URL) error {
	m.idCounter++
	url.ID = m.idCounter
	url.CreatedAt = time.Now()
	m.urls[url.ShortCode] = url
	return nil
}

func (m *mockPostgresDB) GetURLByShortCode(shortCode string) (*models.URL, error) {
	if url, exists := m.urls[shortCode]; exists && url.DeletedAt == nil {
		return url, nil
	}
	return nil, sql.ErrNoRows
}

func (m *mockPostgresDB) SoftDeleteURL(shortCode string) error {
	if url, exists := m.urls[shortCode]; exists && url.DeletedAt == nil {
		now := time.Now()
		url.DeletedAt = &now
		return nil
	}
	return sql.ErrNoRows
}

func (m *mockPostgresDB) Close() error {
	return nil
}

func (m *mockPostgresDB) SetDB(db interface{}) {
}

type mockInfluxStore struct {
	events []*models.RedirectEvent
}

func (m *mockInfluxStore) StoreRedirectEvent(event *models.RedirectEvent) error {
	m.events = append(m.events, event)
	return nil
}

func (m *mockInfluxStore) GetURLStats(shortCode string, from, to *time.Time) (*models.URLStats, error) {
	count := int64(0)
	for _, event := range m.events {
		if event.ShortCode == shortCode {
			count++
		}
	}

	return &models.URLStats{
		ShortCode:     shortCode,
		TotalClicks:   count,
		UniqueClicks:  count,
		ClicksByDay:   make(map[string]int64),
		TopReferers:   make(map[string]int64),
		TopUserAgents: make(map[string]int64),
		CreatedAt:     time.Now(),
		LastClick:     nil,
	}, nil
}

func (m *mockInfluxStore) Close() {
}

type mockKafkaProducer struct {
	events []*models.RedirectEvent
}

func (m *mockKafkaProducer) SendRedirectEvent(event *models.RedirectEvent) error {
	m.events = append(m.events, event)
	return nil
}

func (m *mockKafkaProducer) Close() error {
	return nil
}

func setupTestApp() (*fiber.App, *mockPostgresDB, *mockInfluxStore, *mockKafkaProducer, *miniredis.Miniredis) {
	mr, _ := miniredis.Run()

	cfg := &config.Config{
		BaseURL:   "https://test.com",
		CacheTTL:  "1h",
		APIKey:    "test-api-key",
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
	}

	mockDB := newMockPostgresDB()
	mockInflux := &mockInfluxStore{}
	mockKafka := &mockKafkaProducer{}

	redis := database.NewRedis(cfg)

	urlRepo := repository.NewPostgresRepository(mockDB)
	cacheRepo := repository.NewRedisRepository(redis)

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	urlHandler := handlers.NewURLHandler(urlService)
	analyticsHandler := handlers.NewAnalyticsHandler(mockInflux)
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(mockKafka)

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")
	api.Post("/shorten", middleware.APIKeyAuth(cfg.APIKey), urlHandler.ShortenURL)
	api.Delete("/delete/:code", middleware.APIKeyAuth(cfg.APIKey), urlHandler.DeleteURL)
	api.Get("/stats/:code", middleware.APIKeyAuth(cfg.APIKey), analyticsHandler.GetURLStats)

	app.Get("/:code", analyticsMiddleware.TrackRedirect(), urlHandler.RedirectToOriginal)

	return app, mockDB, mockInflux, mockKafka, mr
}

func TestIntegration_FullWorkflow(t *testing.T) {
	app, mockDB, _, mockKafka, mr := setupTestApp()
	defer mr.Close()

	shortenReq := models.ShortenRequest{
		URL: "https://example.com",
	}
	bodyBytes, _ := json.Marshal(shortenReq)

	req, _ := http.NewRequest("POST", "/api/v1/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-api-key")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var shortenResp models.ShortenResponse
	json.NewDecoder(resp.Body).Decode(&shortenResp)

	assert.NotEmpty(t, shortenResp.ShortCode)
	assert.Equal(t, "https://example.com", shortenResp.OriginalURL)
	assert.Contains(t, shortenResp.ShortURL, shortenResp.ShortCode)

	assert.Len(t, mockDB.urls, 1)

	redirectReq, _ := http.NewRequest("GET", "/"+shortenResp.ShortCode, nil)
	redirectReq.Header.Set("User-Agent", "Test Browser")
	redirectReq.Header.Set("Referer", "https://google.com")

	redirectResp, err := app.Test(redirectReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, redirectResp.StatusCode)
	assert.Equal(t, "https://example.com", redirectResp.Header.Get("Location"))

	time.Sleep(10 * time.Millisecond)
	assert.Len(t, mockKafka.events, 1)

	event := mockKafka.events[0]
	assert.Equal(t, shortenResp.ShortCode, event.ShortCode)
	assert.Equal(t, "Test Browser", event.UserAgent)
	assert.Equal(t, "https://google.com", event.Referer)

	statsReq, _ := http.NewRequest("GET", "/api/v1/stats/"+shortenResp.ShortCode, nil)
	statsReq.Header.Set("Authorization", "Bearer test-api-key")

	statsResp, err := app.Test(statsReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, statsResp.StatusCode)

	deleteReq, _ := http.NewRequest("DELETE", "/api/v1/delete/"+shortenResp.ShortCode, nil)
	deleteReq.Header.Set("Authorization", "Bearer test-api-key")

	deleteResp, err := app.Test(deleteReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, deleteResp.StatusCode)

	notFoundReq, _ := http.NewRequest("GET", "/"+shortenResp.ShortCode, nil)
	notFoundResp, err := app.Test(notFoundReq)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, notFoundResp.StatusCode)
}

func TestIntegration_HealthCheck(t *testing.T) {
	app, _, _, _, mr := setupTestApp()
	defer mr.Close()

	req, _ := http.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var healthResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&healthResp)

	assert.Equal(t, "ok", healthResp["status"])
}

func TestIntegration_Unauthorized(t *testing.T) {
	app, _, _, _, mr := setupTestApp()
	defer mr.Close()

	shortenReq := models.ShortenRequest{
		URL: "https://example.com",
	}
	bodyBytes, _ := json.Marshal(shortenReq)

	req, _ := http.NewRequest("POST", "/api/v1/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
}

func TestIntegration_NotFound(t *testing.T) {
	app, _, _, _, mr := setupTestApp()
	defer mr.Close()

	req, _ := http.NewRequest("GET", "/nonexistent", nil)
	resp, err := app.Test(req)

	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestIntegration_CacheHit(t *testing.T) {
	app, mockDB, _, _, mr := setupTestApp()
	defer mr.Close()

	shortenReq := models.ShortenRequest{
		URL: "https://example.com",
	}
	bodyBytes, _ := json.Marshal(shortenReq)

	req, _ := http.NewRequest("POST", "/api/v1/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-api-key")

	resp, err := app.Test(req)
	assert.NoError(t, err)

	var shortenResp models.ShortenResponse
	json.NewDecoder(resp.Body).Decode(&shortenResp)

	redirectReq1, _ := http.NewRequest("GET", "/"+shortenResp.ShortCode, nil)
	redirectResp1, err := app.Test(redirectReq1)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, redirectResp1.StatusCode)

	redirectReq2, _ := http.NewRequest("GET", "/"+shortenResp.ShortCode, nil)
	redirectResp2, err := app.Test(redirectReq2)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, redirectResp2.StatusCode)

	assert.Len(t, mockDB.urls, 1)
}
