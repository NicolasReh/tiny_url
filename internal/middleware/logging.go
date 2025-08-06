package middleware

import (
	"time"

	"tiny_url/internal/logger"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func StructuredLogging() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)
		status := c.Response().StatusCode()
		method := c.Method()
		path := c.Path()
		ip := c.IP()
		userAgent := c.Get("User-Agent")

		fields := []zap.Field{
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("duration", duration),
			zap.String("ip", ip),
			zap.String("user_agent", userAgent),
			zap.String("request_id", c.Get("X-Request-ID")),
		}

		if err != nil {
			fields = append(fields, zap.Error(err))
			logger.Error("HTTP request failed", fields...)
		} else {
			logger.Info("HTTP request completed", fields...)
		}

		return err
	}
}
