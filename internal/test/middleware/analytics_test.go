package middleware_test

import (
	"net/http"
	"testing"
	"time"
	"tiny_url/internal/analytics"
	"tiny_url/internal/middleware"
	"tiny_url/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockKafkaProducer struct {
	sendRedirectEventFunc func(*models.RedirectEvent) error
	events                []*models.RedirectEvent
}

var _ analytics.KafkaProducerInterface = (*mockKafkaProducer)(nil)

func (m *mockKafkaProducer) SendRedirectEvent(event *models.RedirectEvent) error {
	m.events = append(m.events, event)
	if m.sendRedirectEventFunc != nil {
		return m.sendRedirectEventFunc(event)
	}
	return nil
}

func (m *mockKafkaProducer) Close() error {
	return nil
}

func TestNewAnalyticsMiddleware(t *testing.T) {
	producer := &mockKafkaProducer{}
	middleware := middleware.NewAnalyticsMiddleware(producer)

	assert.NotNil(t, middleware)
}

func TestAnalyticsMiddleware_TrackRedirect_Success(t *testing.T) {
	producer := &mockKafkaProducer{}
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(producer)

	app := fiber.New()
	app.Get("/:code", analyticsMiddleware.TrackRedirect(), func(c *fiber.Ctx) error {
		return c.Redirect("https://example.com", fiber.StatusMovedPermanently)
	})

	req, _ := http.NewRequest("GET", "/abc123", nil)
	req.Header.Set("User-Agent", "Mozilla/5.0")
	req.Header.Set("Referer", "https://google.com")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, resp.StatusCode)

	time.Sleep(10 * time.Millisecond)
	assert.Len(t, producer.events, 1)

	event := producer.events[0]
	assert.Equal(t, "abc123", event.ShortCode)
	assert.Equal(t, "Mozilla/5.0", event.UserAgent)
	assert.Equal(t, "https://google.com", event.Referer)
	assert.NotEmpty(t, event.IP)
}

func TestAnalyticsMiddleware_TrackRedirect_NonRedirect(t *testing.T) {
	producer := &mockKafkaProducer{}
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(producer)

	app := fiber.New()
	app.Get("/:code", analyticsMiddleware.TrackRedirect(), func(c *fiber.Ctx) error {
		return c.SendString("not found")
	})

	req, _ := http.NewRequest("GET", "/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	assert.Len(t, producer.events, 0)
}

func TestAnalyticsMiddleware_TrackRedirect_HandlerError(t *testing.T) {
	producer := &mockKafkaProducer{}
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(producer)

	app := fiber.New()
	app.Get("/:code", analyticsMiddleware.TrackRedirect(), func(c *fiber.Ctx) error {
		return fiber.NewError(fiber.StatusInternalServerError, "internal error")
	})

	req, _ := http.NewRequest("GET", "/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	assert.Len(t, producer.events, 0)
}

func TestAnalyticsMiddleware_TrackRedirect_KafkaError(t *testing.T) {
	producer := &mockKafkaProducer{
		sendRedirectEventFunc: func(event *models.RedirectEvent) error {
			return assert.AnError
		},
	}
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(producer)

	app := fiber.New()
	app.Get("/:code", analyticsMiddleware.TrackRedirect(), func(c *fiber.Ctx) error {
		return c.Redirect("https://example.com", fiber.StatusMovedPermanently)
	})

	req, _ := http.NewRequest("GET", "/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, resp.StatusCode)
}

func TestAnalyticsMiddleware_GetRealIP(t *testing.T) {
	producer := &mockKafkaProducer{}
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(producer)

	tests := []struct {
		name           string
		headers        map[string]string
		expectedIPPart string
	}{
		{
			name: "CloudFlare-Connecting-IP",
			headers: map[string]string{
				"CF-Connecting-IP": "1.2.3.4",
			},
			expectedIPPart: "1.2.3.4",
		},
		{
			name: "X-Real-IP",
			headers: map[string]string{
				"X-Real-IP": "5.6.7.8",
			},
			expectedIPPart: "5.6.7.8",
		},
		{
			name: "X-Forwarded-For",
			headers: map[string]string{
				"X-Forwarded-For": "9.10.11.12, 13.14.15.16",
			},
			expectedIPPart: "9.10.11.12",
		},
		{
			name: "X-Forwarded-For-Single",
			headers: map[string]string{
				"X-Forwarded-For": "17.18.19.20",
			},
			expectedIPPart: "17.18.19.20",
		},
		{
			name: "Precedence-CloudFlare-First",
			headers: map[string]string{
				"CF-Connecting-IP": "1.1.1.1",
				"X-Real-IP":        "2.2.2.2",
				"X-Forwarded-For":  "3.3.3.3",
			},
			expectedIPPart: "1.1.1.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			producer.events = nil

			app := fiber.New()
			app.Get("/:code", analyticsMiddleware.TrackRedirect(), func(c *fiber.Ctx) error {
				return c.Redirect("https://example.com", fiber.StatusMovedPermanently)
			})

			req, _ := http.NewRequest("GET", "/abc123", nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			resp, err := app.Test(req)
			assert.NoError(t, err)
			assert.Equal(t, fiber.StatusMovedPermanently, resp.StatusCode)

			time.Sleep(10 * time.Millisecond)
			assert.Len(t, producer.events, 1)

			event := producer.events[0]
			assert.Equal(t, tt.expectedIPPart, event.IP)
		})
	}
}

func TestAnalyticsMiddleware_EmptyHeaders(t *testing.T) {
	producer := &mockKafkaProducer{}
	analyticsMiddleware := middleware.NewAnalyticsMiddleware(producer)

	app := fiber.New()
	app.Get("/:code", analyticsMiddleware.TrackRedirect(), func(c *fiber.Ctx) error {
		return c.Redirect("https://example.com", fiber.StatusMovedPermanently)
	})

	req, _ := http.NewRequest("GET", "/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, resp.StatusCode)

	time.Sleep(10 * time.Millisecond)
	assert.Len(t, producer.events, 1)

	event := producer.events[0]
	assert.Equal(t, "abc123", event.ShortCode)
	assert.Equal(t, "", event.UserAgent)
	assert.Equal(t, "", event.Referer)
	assert.NotEmpty(t, event.IP)
}
