package middleware

import (
	"net"
	"strings"
	"time"

	"tiny_url/internal/analytics"
	"tiny_url/internal/models"

	"github.com/gofiber/fiber/v2"
)

type AnalyticsMiddleware struct {
	producer analytics.KafkaProducerInterface
}

func NewAnalyticsMiddleware(producer analytics.KafkaProducerInterface) *AnalyticsMiddleware {
	return &AnalyticsMiddleware{
		producer: producer,
	}
}

func (m *AnalyticsMiddleware) TrackRedirect() fiber.Handler {
	return func(c *fiber.Ctx) error {
		shortCode := c.Params("code")

		err := c.Next()

		if err == nil && c.Response().StatusCode() >= 300 && c.Response().StatusCode() < 400 {
			userAgent := c.Get("User-Agent")
			ip := getRealIP(c)
			referer := c.Get("Referer")

			go func() {
				event := &models.RedirectEvent{
					ShortCode: shortCode,
					UserAgent: userAgent,
					IP:        ip,
					Referer:   referer,
					Timestamp: time.Now().UTC(),
				}

				if sendErr := m.producer.SendRedirectEvent(event); sendErr != nil {
					_ = sendErr
				}
			}()
		}

		return err
	}
}

func getRealIP(c *fiber.Ctx) string {
	if ip := c.Get("CF-Connecting-IP"); ip != "" {
		return ip
	}
	if ip := c.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if ip := c.Get("X-Forwarded-For"); ip != "" {
		if ips := strings.Split(ip, ","); len(ips) > 0 {
			return strings.TrimSpace(ips[0])
		}
	}

	ip, _, _ := net.SplitHostPort(c.Context().RemoteAddr().String())
	return ip
}
