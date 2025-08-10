package handlers

import (
	"time"

	"tiny_url/internal/analytics"
	"tiny_url/internal/models"

	"github.com/gofiber/fiber/v2"
)

type AnalyticsHandler struct {
	store analytics.InfluxStoreInterface
}

func NewAnalyticsHandler(store analytics.InfluxStoreInterface) *AnalyticsHandler {
	return &AnalyticsHandler{
		store: store,
	}
}

func (h *AnalyticsHandler) GetURLStats(c *fiber.Ctx) error {
	shortCode := c.Params("code")
	if shortCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Short code required",
		})
	}

	var req models.StatsRequest
	req.ShortCode = shortCode

	if fromStr := c.Query("from"); fromStr != "" {
		if from, err := time.Parse(time.RFC3339, fromStr); err == nil {
			req.From = &from
		}
	}

	if toStr := c.Query("to"); toStr != "" {
		if to, err := time.Parse(time.RFC3339, toStr); err == nil {
			req.To = &to
		}
	}

	stats, err := h.store.GetURLStats(req.ShortCode, req.From, req.To)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error retrieving statistics",
		})
	}

	return c.JSON(stats)
}
