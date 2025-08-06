package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	"tiny_url/internal/config"
	"tiny_url/internal/database"
	"tiny_url/internal/models"
	"tiny_url/internal/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

type URLHandler struct {
	postgres *database.PostgresDB
	redis    *database.RedisCache
	config   *config.Config
}

func NewURLHandler(postgres *database.PostgresDB, redis *database.RedisCache, config *config.Config) *URLHandler {
	return &URLHandler{
		postgres: postgres,
		redis:    redis,
		config:   config,
	}
}

func (h *URLHandler) ShortenURL(c *fiber.Ctx) error {
	var req models.ShortenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request format",
		})
	}

	if _, err := url.ParseRequestURI(req.URL); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid URL",
		})
	}

	var shortCode string
	var err error
	for {
		shortCode, err = utils.GenerateShortCode(6)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error generating short code",
			})
		}

		_, err = h.postgres.GetURLByShortCode(shortCode)
		if err == sql.ErrNoRows {
			break
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error verifying short code",
			})
		}
	}

	urlModel := &models.URL{
		ShortCode:   shortCode,
		OriginalURL: req.URL,
	}

	if err := h.postgres.SaveURL(urlModel); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error saving URL",
		})
	}

	ctx := context.Background()
	h.redis.Set(ctx, shortCode, urlModel, 24*time.Hour)

	shortURL := fmt.Sprintf("%s/%s", h.config.BaseURL, shortCode)

	response := models.ShortenResponse{
		ShortURL:    shortURL,
		OriginalURL: req.URL,
		ShortCode:   shortCode,
	}

	return c.Status(fiber.StatusCreated).JSON(response)
}

func (h *URLHandler) RedirectToOriginal(c *fiber.Ctx) error {
	shortCode := c.Params("code")
	if shortCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Short code required",
		})
	}

	ctx := context.Background()
	var urlModel *models.URL
	var err error

	urlModel, err = h.redis.Get(ctx, shortCode)
	if err == redis.Nil {
		urlModel, err = h.postgres.GetURLByShortCode(shortCode)
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "URL not found",
			})
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error searching URL",
			})
		}

		h.redis.Set(ctx, shortCode, urlModel, 24*time.Hour)
	} else if err != nil {
		urlModel, err = h.postgres.GetURLByShortCode(shortCode)
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "URL not found",
			})
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error searching URL",
			})
		}
	}

	go func() {
		h.postgres.IncrementClicks(shortCode)
	}()

	return c.Redirect(urlModel.OriginalURL, fiber.StatusMovedPermanently)
}

func (h *URLHandler) GetURLStats(c *fiber.Ctx) error {
	shortCode := c.Params("code")
	if shortCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Short code required",
		})
	}

	urlModel, err := h.postgres.GetURLByShortCode(shortCode)
	if err == sql.ErrNoRows {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "URL not found",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error searching URL",
		})
	}

	return c.JSON(fiber.Map{
		"short_code":   urlModel.ShortCode,
		"original_url": urlModel.OriginalURL,
		"created_at":   urlModel.CreatedAt,
		"clicks":       urlModel.Clicks,
	})
}
