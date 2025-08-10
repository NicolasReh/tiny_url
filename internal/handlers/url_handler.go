package handlers

import (
	"errors"

	"tiny_url/internal/apperrors"
	"tiny_url/internal/models"
	"tiny_url/internal/service"

	"github.com/gofiber/fiber/v2"
)

type URLHandler struct {
	urlService service.URLService
}

func NewURLHandler(urlService service.URLService) *URLHandler {
	return &URLHandler{
		urlService: urlService,
	}
}

func (h *URLHandler) ShortenURL(c *fiber.Ctx) error {
	var req models.ShortenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request format",
		})
	}

	response, err := h.urlService.ShortenURL(req.URL)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrInvalidURL):
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": apperrors.ErrInvalidURL.Error()})
		case errors.Is(err, apperrors.ErrDomainNotAllowed):
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": apperrors.ErrDomainNotAllowed.Error()})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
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

	urlModel, err := h.urlService.GetOriginalURL(shortCode)
	if err != nil {
		if errors.Is(err, apperrors.ErrURLNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": apperrors.ErrURLNotFound.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Redirect(urlModel.OriginalURL, fiber.StatusMovedPermanently)
}

func (h *URLHandler) DeleteURL(c *fiber.Ctx) error {
	shortCode := c.Params("code")
	if shortCode == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Short code required",
		})
	}

	err := h.urlService.DeleteURL(shortCode)
	if err != nil {
		if errors.Is(err, apperrors.ErrURLNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": apperrors.ErrURLNotFound.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message":    "URL deleted successfully",
		"short_code": shortCode,
	})
}
