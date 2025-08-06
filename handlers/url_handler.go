package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"time"

	"tiny_url/config"
	"tiny_url/database"
	"tiny_url/models"
	"tiny_url/utils"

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
			"error": "Formato de request inválido",
		})
	}

	// Validar que la URL sea válida
	if _, err := url.ParseRequestURI(req.URL); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "URL inválida",
		})
	}

	// Generar código corto único
	var shortCode string
	var err error
	for {
		shortCode, err = utils.GenerateShortCode(6)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error generando código corto",
			})
		}

		// Verificar que el código no exista
		_, err = h.postgres.GetURLByShortCode(shortCode)
		if err == sql.ErrNoRows {
			break // Código único encontrado
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error verificando código corto",
			})
		}
	}

	// Crear URL en la base de datos
	urlModel := &models.URL{
		ShortCode:   shortCode,
		OriginalURL: req.URL,
	}

	if err := h.postgres.SaveURL(urlModel); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error guardando URL",
		})
	}

	// Guardar en caché (expira en 24 horas)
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
			"error": "Código corto requerido",
		})
	}

	ctx := context.Background()
	var urlModel *models.URL
	var err error

	// Intentar obtener de caché primero
	urlModel, err = h.redis.Get(ctx, shortCode)
	if err == redis.Nil {
		// No está en caché, buscar en base de datos
		urlModel, err = h.postgres.GetURLByShortCode(shortCode)
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "URL no encontrada",
			})
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error buscando URL",
			})
		}

		// Guardar en caché para próximas consultas
		h.redis.Set(ctx, shortCode, urlModel, 24*time.Hour)
	} else if err != nil {
		// Error de caché, intentar con base de datos
		urlModel, err = h.postgres.GetURLByShortCode(shortCode)
		if err == sql.ErrNoRows {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "URL no encontrada",
			})
		}
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error buscando URL",
			})
		}
	}

	// Incrementar contador de clicks de forma asíncrona
	go func() {
		h.postgres.IncrementClicks(shortCode)
	}()

	// Redirigir a la URL original
	return c.Redirect(urlModel.OriginalURL, fiber.StatusMovedPermanently)
}

func (h *URLHandler) GetURLStats(c *fiber.Ctx) error {
	shortCode := c.Params("code")
	if shortCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Código corto requerido",
		})
	}

	urlModel, err := h.postgres.GetURLByShortCode(shortCode)
	if err == sql.ErrNoRows {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "URL no encontrada",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Error buscando URL",
		})
	}

	return c.JSON(fiber.Map{
		"short_code":   urlModel.ShortCode,
		"original_url": urlModel.OriginalURL,
		"created_at":   urlModel.CreatedAt,
		"clicks":       urlModel.Clicks,
	})
}
