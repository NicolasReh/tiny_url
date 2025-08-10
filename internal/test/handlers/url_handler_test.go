package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"tiny_url/internal/apperrors"
	"tiny_url/internal/handlers"
	"tiny_url/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockURLService struct {
	shortenURLFunc     func(string) (*models.ShortenResponse, error)
	getOriginalURLFunc func(string) (*models.URL, error)
	deleteURLFunc      func(string) error
}

func (m *mockURLService) ShortenURL(originalURL string) (*models.ShortenResponse, error) {
	if m.shortenURLFunc != nil {
		return m.shortenURLFunc(originalURL)
	}
	return nil, nil
}

func (m *mockURLService) GetOriginalURL(shortCode string) (*models.URL, error) {
	if m.getOriginalURLFunc != nil {
		return m.getOriginalURLFunc(shortCode)
	}
	return nil, apperrors.ErrURLNotFound
}

func (m *mockURLService) DeleteURL(shortCode string) error {
	if m.deleteURLFunc != nil {
		return m.deleteURLFunc(shortCode)
	}
	return nil
}

func TestNewURLHandler(t *testing.T) {
	service := &mockURLService{}
	handler := handlers.NewURLHandler(service)

	assert.NotNil(t, handler)
}

func TestURLHandler_ShortenURL(t *testing.T) {
	service := &mockURLService{
		shortenURLFunc: func(originalURL string) (*models.ShortenResponse, error) {
			return &models.ShortenResponse{
				ShortURL:    "https://me.li/abc123",
				OriginalURL: originalURL,
				ShortCode:   "abc123",
			}, nil
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Post("/shorten", handler.ShortenURL)

	reqBody := models.ShortenRequest{
		URL: "https://example.com",
	}

	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusCreated, resp.StatusCode)

	var response models.ShortenResponse
	json.NewDecoder(resp.Body).Decode(&response)

	assert.Equal(t, "https://me.li/abc123", response.ShortURL)
	assert.Equal(t, "https://example.com", response.OriginalURL)
	assert.Equal(t, "abc123", response.ShortCode)
}

func TestURLHandler_ShortenURL_InvalidJSON(t *testing.T) {
	service := &mockURLService{}
	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Post("/shorten", handler.ShortenURL)

	req, _ := http.NewRequest("POST", "/shorten", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestURLHandler_ShortenURL_InvalidURL(t *testing.T) {
	service := &mockURLService{
		shortenURLFunc: func(originalURL string) (*models.ShortenResponse, error) {
			return nil, apperrors.ErrInvalidURL
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Post("/shorten", handler.ShortenURL)

	reqBody := models.ShortenRequest{
		URL: "invalid-url",
	}

	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}

func TestURLHandler_ShortenURL_DomainNotAllowed(t *testing.T) {
	service := &mockURLService{
		shortenURLFunc: func(originalURL string) (*models.ShortenResponse, error) {
			return nil, apperrors.ErrDomainNotAllowed
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Post("/shorten", handler.ShortenURL)

	reqBody := models.ShortenRequest{
		URL: "https://blocked.com",
	}

	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusForbidden, resp.StatusCode)
}

func TestURLHandler_ShortenURL_InternalError(t *testing.T) {
	service := &mockURLService{
		shortenURLFunc: func(originalURL string) (*models.ShortenResponse, error) {
			return nil, errors.New("internal error")
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Post("/shorten", handler.ShortenURL)

	reqBody := models.ShortenRequest{
		URL: "https://example.com",
	}

	bodyBytes, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/shorten", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
}

func TestURLHandler_RedirectToOriginal(t *testing.T) {
	service := &mockURLService{
		getOriginalURLFunc: func(shortCode string) (*models.URL, error) {
			if shortCode == "abc123" {
				return &models.URL{
					ShortCode:   "abc123",
					OriginalURL: "https://example.com",
				}, nil
			}
			return nil, apperrors.ErrURLNotFound
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Get("/:code", handler.RedirectToOriginal)

	req, _ := http.NewRequest("GET", "/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusMovedPermanently, resp.StatusCode)
	assert.Equal(t, "https://example.com", resp.Header.Get("Location"))
}

func TestURLHandler_RedirectToOriginal_EmptyCode(t *testing.T) {
	service := &mockURLService{}
	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Get("/:code", handler.RedirectToOriginal)

	req, _ := http.NewRequest("GET", "/", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestURLHandler_RedirectToOriginal_NotFound(t *testing.T) {
	service := &mockURLService{
		getOriginalURLFunc: func(shortCode string) (*models.URL, error) {
			return nil, apperrors.ErrURLNotFound
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Get("/:code", handler.RedirectToOriginal)

	req, _ := http.NewRequest("GET", "/notfound", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestURLHandler_RedirectToOriginal_InternalError(t *testing.T) {
	service := &mockURLService{
		getOriginalURLFunc: func(shortCode string) (*models.URL, error) {
			return nil, errors.New("internal error")
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Get("/:code", handler.RedirectToOriginal)

	req, _ := http.NewRequest("GET", "/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
}

func TestURLHandler_DeleteURL(t *testing.T) {
	service := &mockURLService{
		deleteURLFunc: func(shortCode string) error {
			if shortCode == "abc123" {
				return nil
			}
			return apperrors.ErrURLNotFound
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Delete("/delete/:code", handler.DeleteURL)

	req, _ := http.NewRequest("DELETE", "/delete/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&response)

	assert.Equal(t, "URL deleted successfully", response["message"])
	assert.Equal(t, "abc123", response["short_code"])
}

func TestURLHandler_DeleteURL_EmptyCode(t *testing.T) {
	service := &mockURLService{}
	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Delete("/delete/:code", handler.DeleteURL)

	req, _ := http.NewRequest("DELETE", "/delete/", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestURLHandler_DeleteURL_NotFound(t *testing.T) {
	service := &mockURLService{
		deleteURLFunc: func(shortCode string) error {
			return apperrors.ErrURLNotFound
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Delete("/delete/:code", handler.DeleteURL)

	req, _ := http.NewRequest("DELETE", "/delete/notfound", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
}

func TestURLHandler_DeleteURL_InternalError(t *testing.T) {
	service := &mockURLService{
		deleteURLFunc: func(shortCode string) error {
			return errors.New("internal error")
		},
	}

	handler := handlers.NewURLHandler(service)

	app := fiber.New()
	app.Delete("/delete/:code", handler.DeleteURL)

	req, _ := http.NewRequest("DELETE", "/delete/abc123", nil)

	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
}
