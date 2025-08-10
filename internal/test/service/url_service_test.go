package service_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"tiny_url/internal/apperrors"
	"tiny_url/internal/config"
	"tiny_url/internal/models"
	"tiny_url/internal/service"

	"github.com/redis/go-redis/v9"
)

type mockURLRepository struct {
	saveFunc           func(*models.URL) error
	getByShortCodeFunc func(string) (*models.URL, error)
	softDeleteFunc     func(string) error
}

func (m *mockURLRepository) Save(url *models.URL) error {
	if m.saveFunc != nil {
		return m.saveFunc(url)
	}
	return nil
}

func (m *mockURLRepository) GetByShortCode(shortCode string) (*models.URL, error) {
	if m.getByShortCodeFunc != nil {
		return m.getByShortCodeFunc(shortCode)
	}
	return nil, apperrors.ErrURLNotFound
}

func (m *mockURLRepository) SoftDelete(shortCode string) error {
	if m.softDeleteFunc != nil {
		return m.softDeleteFunc(shortCode)
	}
	return nil
}

type mockCacheRepository struct {
	setFunc    func(context.Context, string, *models.URL, time.Duration) error
	getFunc    func(context.Context, string) (*models.URL, error)
	deleteFunc func(context.Context, string) error
}

func (m *mockCacheRepository) Set(ctx context.Context, key string, url *models.URL, expiration time.Duration) error {
	if m.setFunc != nil {
		return m.setFunc(ctx, key, url, expiration)
	}
	return nil
}

func (m *mockCacheRepository) Get(ctx context.Context, key string) (*models.URL, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, key)
	}
	return nil, redis.Nil
}

func (m *mockCacheRepository) Delete(ctx context.Context, key string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, key)
	}
	return nil
}

func TestNewURLService(t *testing.T) {
	urlRepo := &mockURLRepository{}
	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	if urlService == nil {
		t.Error("NewURLService() returned nil")
	}
}

func TestURLService_ShortenURL(t *testing.T) {
	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, apperrors.ErrURLNotFound
		},
		saveFunc: func(url *models.URL) error {
			url.ID = 1
			url.CreatedAt = time.Now()
			return nil
		},
	}

	cacheRepo := &mockCacheRepository{}

	cfg := &config.Config{
		BaseURL:  "https://me.li",
		CacheTTL: "24h",
	}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	response, err := urlService.ShortenURL("https://example.com")

	if err != nil {
		t.Errorf("ShortenURL() error = %v", err)
	}

	if response == nil {
		t.Fatal("ShortenURL() returned nil response")
	}

	if response.OriginalURL != "https://example.com" {
		t.Errorf("Response.OriginalURL = %v, want %v", response.OriginalURL, "https://example.com")
	}

	if len(response.ShortCode) != 6 {
		t.Errorf("Response.ShortCode length = %v, want %v", len(response.ShortCode), 6)
	}

	expectedShortURL := "https://me.li/" + response.ShortCode
	if response.ShortURL != expectedShortURL {
		t.Errorf("Response.ShortURL = %v, want %v", response.ShortURL, expectedShortURL)
	}
}

func TestURLService_ShortenURL_InvalidURL(t *testing.T) {
	urlRepo := &mockURLRepository{}
	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	tests := []string{
		"invalid-url",
		"not-a-url",
		"",
		"javascript:alert('xss')",
		"data:text/html,<script>alert('xss')</script>",
	}

	for _, url := range tests {
		_, err := urlService.ShortenURL(url)
		if !errors.Is(err, apperrors.ErrInvalidURL) {
			t.Errorf("ShortenURL(%v) should return ErrInvalidURL, got %v", url, err)
		}
	}
}

func TestURLService_ShortenURL_DomainNotAllowed(t *testing.T) {
	urlRepo := &mockURLRepository{}
	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{
		AllowedDomains: []string{"allowed.com"},
	}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	_, err := urlService.ShortenURL("https://notallowed.com")
	if !errors.Is(err, apperrors.ErrDomainNotAllowed) {
		t.Errorf("Expected ErrDomainNotAllowed, got %v", err)
	}
}

func TestURLService_ShortenURL_RepositoryError(t *testing.T) {
	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, errors.New("database error")
		},
	}

	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	_, err := urlService.ShortenURL("https://example.com")
	if err == nil {
		t.Error("Expected error from ShortenURL")
	}
}

func TestURLService_ShortenURL_SaveError(t *testing.T) {
	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, apperrors.ErrURLNotFound
		},
		saveFunc: func(url *models.URL) error {
			return errors.New("save error")
		},
	}

	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	_, err := urlService.ShortenURL("https://example.com")
	if err == nil {
		t.Error("Expected error from ShortenURL")
	}
}

func TestURLService_GetOriginalURL_FromCache(t *testing.T) {
	expectedURL := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	urlRepo := &mockURLRepository{}
	cacheRepo := &mockCacheRepository{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			if key == "abc123" {
				return expectedURL, nil
			}
			return nil, redis.Nil
		},
	}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	url, err := urlService.GetOriginalURL("abc123")

	if err != nil {
		t.Errorf("GetOriginalURL() error = %v", err)
	}

	if url.ShortCode != expectedURL.ShortCode {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, expectedURL.ShortCode)
	}
}

func TestURLService_GetOriginalURL_FromDatabase(t *testing.T) {
	expectedURL := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			if shortCode == "abc123" {
				return expectedURL, nil
			}
			return nil, apperrors.ErrURLNotFound
		},
	}

	cacheRepo := &mockCacheRepository{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			return nil, redis.Nil
		},
	}

	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	url, err := urlService.GetOriginalURL("abc123")

	if err != nil {
		t.Errorf("GetOriginalURL() error = %v", err)
	}

	if url.ShortCode != expectedURL.ShortCode {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, expectedURL.ShortCode)
	}
}

func TestURLService_GetOriginalURL_NotFound(t *testing.T) {
	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, apperrors.ErrURLNotFound
		},
	}

	cacheRepo := &mockCacheRepository{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			return nil, redis.Nil
		},
	}

	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	url, err := urlService.GetOriginalURL("notfound")

	if url != nil {
		t.Error("Expected nil URL for not found")
	}

	if !errors.Is(err, apperrors.ErrURLNotFound) {
		t.Errorf("Expected ErrURLNotFound, got %v", err)
	}
}

func TestURLService_GetOriginalURL_DatabaseError(t *testing.T) {
	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, errors.New("database error")
		},
	}

	cacheRepo := &mockCacheRepository{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			return nil, redis.Nil
		},
	}

	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	url, err := urlService.GetOriginalURL("abc123")

	if url != nil {
		t.Error("Expected nil URL on error")
	}

	if err == nil {
		t.Error("Expected error from GetOriginalURL")
	}
}

func TestURLService_GetOriginalURL_CacheError_FallbackToDatabase(t *testing.T) {
	expectedURL := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return expectedURL, nil
		},
	}

	cacheRepo := &mockCacheRepository{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			return nil, errors.New("cache error")
		},
	}

	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	url, err := urlService.GetOriginalURL("abc123")

	if err != nil {
		t.Errorf("GetOriginalURL() error = %v", err)
	}

	if url.ShortCode != expectedURL.ShortCode {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, expectedURL.ShortCode)
	}
}

func TestURLService_DeleteURL(t *testing.T) {
	urlRepo := &mockURLRepository{
		softDeleteFunc: func(shortCode string) error {
			return nil
		},
	}

	cacheRepo := &mockCacheRepository{
		deleteFunc: func(ctx context.Context, key string) error {
			return nil
		},
	}

	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	err := urlService.DeleteURL("abc123")

	if err != nil {
		t.Errorf("DeleteURL() error = %v", err)
	}
}

func TestURLService_DeleteURL_NotFound(t *testing.T) {
	urlRepo := &mockURLRepository{
		softDeleteFunc: func(shortCode string) error {
			return apperrors.ErrURLNotFound
		},
	}

	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	err := urlService.DeleteURL("notfound")

	if !errors.Is(err, apperrors.ErrURLNotFound) {
		t.Errorf("Expected ErrURLNotFound, got %v", err)
	}
}

func TestURLService_DeleteURL_RepositoryError(t *testing.T) {
	urlRepo := &mockURLRepository{
		softDeleteFunc: func(shortCode string) error {
			return errors.New("database error")
		},
	}

	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	err := urlService.DeleteURL("abc123")

	if err == nil {
		t.Error("Expected error from DeleteURL")
	}
}

func TestURLService_DeleteURL_CacheError(t *testing.T) {
	urlRepo := &mockURLRepository{
		softDeleteFunc: func(shortCode string) error {
			return nil
		},
	}

	cacheRepo := &mockCacheRepository{
		deleteFunc: func(ctx context.Context, key string) error {
			return errors.New("cache error")
		},
	}

	cfg := &config.Config{}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	err := urlService.DeleteURL("abc123")

	if err == nil {
		t.Error("Expected error from DeleteURL due to cache error")
	}
}

func TestURLService_ShortenURL_CodeCollision(t *testing.T) {
	callCount := 0
	urlRepo := &mockURLRepository{
		getByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			callCount++
			if callCount == 1 {
				return &models.URL{ShortCode: shortCode}, nil
			}
			return nil, apperrors.ErrURLNotFound
		},
		saveFunc: func(url *models.URL) error {
			url.ID = 1
			url.CreatedAt = time.Now()
			return nil
		},
	}

	cacheRepo := &mockCacheRepository{}
	cfg := &config.Config{
		BaseURL:  "https://me.li",
		CacheTTL: "24h",
	}

	urlService := service.NewURLService(urlRepo, cacheRepo, cfg)

	response, err := urlService.ShortenURL("https://example.com")

	if err != nil {
		t.Errorf("ShortenURL() error = %v", err)
	}

	if response == nil {
		t.Fatal("ShortenURL() returned nil response")
	}

	if callCount < 2 {
		t.Errorf("Expected at least 2 calls to GetByShortCode, got %v", callCount)
	}
}
