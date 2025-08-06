package service

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"

	"tiny_url/internal/config"
	"tiny_url/internal/logger"
	"tiny_url/internal/middleware"
	"tiny_url/internal/models"
	"tiny_url/internal/repository"
	"tiny_url/internal/utils"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type urlService struct {
	urlRepo   repository.URLRepository
	cacheRepo repository.CacheRepository
	config    *config.Config
}

func NewURLService(urlRepo repository.URLRepository, cacheRepo repository.CacheRepository, config *config.Config) URLService {
	return &urlService{
		urlRepo:   urlRepo,
		cacheRepo: cacheRepo,
		config:    config,
	}
}

func (s *urlService) ShortenURL(originalURL string) (*models.ShortenResponse, error) {
	logger.Info("Starting URL shortening process",
		zap.String("original_url", originalURL))

	if _, err := url.ParseRequestURI(originalURL); err != nil {
		logger.Error("Invalid URL provided",
			zap.String("original_url", originalURL),
			zap.Error(err))
		return nil, fmt.Errorf("invalid URL")
	}

	var shortCode string
	var err error
	attempts := 0
	for {
		attempts++
		shortCode, err = utils.GenerateShortCode(6)
		if err != nil {
			logger.Error("Error generating short code",
				zap.Error(err),
				zap.Int("attempts", attempts))
			return nil, fmt.Errorf("error generating short code: %w", err)
		}

		_, err = s.urlRepo.GetByShortCode(shortCode)
		if err == sql.ErrNoRows {
			break
		}
		if err != nil {
			logger.Error("Error verifying short code",
				zap.String("short_code", shortCode),
				zap.Error(err))
			return nil, fmt.Errorf("error verifying short code: %w", err)
		}
	}

	if attempts > 1 {
		logger.Info("Generated unique short code after multiple attempts",
			zap.String("short_code", shortCode),
			zap.Int("attempts", attempts))
	}

	urlModel := &models.URL{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
	}

	if err := s.urlRepo.Save(urlModel); err != nil {
		logger.Error("Error saving URL to database",
			zap.String("short_code", shortCode),
			zap.String("original_url", originalURL),
			zap.Error(err))
		return nil, fmt.Errorf("error saving URL: %w", err)
	}

	ctx := context.Background()
	s.cacheRepo.Set(ctx, shortCode, urlModel, s.config.GetCacheTTL())

	middleware.IncrementURLShorten()

	shortURL := fmt.Sprintf("%s/%s", s.config.BaseURL, shortCode)

	logger.Info("URL shortened successfully",
		zap.String("short_code", shortCode),
		zap.String("short_url", shortURL),
		zap.String("original_url", originalURL))

	return &models.ShortenResponse{
		ShortURL:    shortURL,
		OriginalURL: originalURL,
		ShortCode:   shortCode,
	}, nil
}

func (s *urlService) GetOriginalURL(shortCode string) (*models.URL, error) {
	logger.Info("Looking up original URL",
		zap.String("short_code", shortCode))

	ctx := context.Background()
	var urlModel *models.URL
	var err error

	urlModel, err = s.cacheRepo.Get(ctx, shortCode)
	if err == redis.Nil {
		middleware.IncrementCacheMiss()
		logger.Debug("Cache miss, querying database",
			zap.String("short_code", shortCode))

		urlModel, err = s.urlRepo.GetByShortCode(shortCode)
		if err == sql.ErrNoRows {
			logger.Warn("URL not found",
				zap.String("short_code", shortCode))
			return nil, fmt.Errorf("URL not found")
		}
		if err != nil {
			logger.Error("Error searching URL in database",
				zap.String("short_code", shortCode),
				zap.Error(err))
			return nil, fmt.Errorf("error searching URL: %w", err)
		}

		s.cacheRepo.Set(ctx, shortCode, urlModel, s.config.GetCacheTTL())
		logger.Debug("URL cached for future requests",
			zap.String("short_code", shortCode))
	} else if err != nil {
		middleware.IncrementCacheMiss()
		logger.Error("Cache error, falling back to database",
			zap.String("short_code", shortCode),
			zap.Error(err))

		urlModel, err = s.urlRepo.GetByShortCode(shortCode)
		if err == sql.ErrNoRows {
			logger.Warn("URL not found in database",
				zap.String("short_code", shortCode))
			return nil, fmt.Errorf("URL not found")
		}
		if err != nil {
			logger.Error("Error searching URL in database",
				zap.String("short_code", shortCode),
				zap.Error(err))
			return nil, fmt.Errorf("error searching URL: %w", err)
		}
	} else {
		middleware.IncrementCacheHit()
		logger.Debug("Cache hit",
			zap.String("short_code", shortCode))
	}

	middleware.IncrementURLRedirect()

	logger.Info("URL redirect successful",
		zap.String("short_code", shortCode),
		zap.String("original_url", urlModel.OriginalURL))

	go func() {
		if err := s.urlRepo.IncrementClicks(shortCode); err != nil {
			logger.Error("Error incrementing click counter",
				zap.String("short_code", shortCode),
				zap.Error(err))
		}
	}()

	return urlModel, nil
}

func (s *urlService) GetURLStats(shortCode string) (*models.URL, error) {
	logger.Info("Getting URL statistics",
		zap.String("short_code", shortCode))

	urlModel, err := s.urlRepo.GetByShortCode(shortCode)
	if err == sql.ErrNoRows {
		logger.Warn("URL not found for stats",
			zap.String("short_code", shortCode))
		return nil, fmt.Errorf("URL not found")
	}
	if err != nil {
		logger.Error("Error getting URL stats",
			zap.String("short_code", shortCode),
			zap.Error(err))
		return nil, fmt.Errorf("error searching URL: %w", err)
	}

	logger.Info("URL stats retrieved successfully",
		zap.String("short_code", shortCode),
		zap.Int("clicks", urlModel.Clicks))

	return urlModel, nil
}

func (s *urlService) DeleteURL(shortCode string) error {
	logger.Info("Deleting URL",
		zap.String("short_code", shortCode))

	if err := s.urlRepo.SoftDelete(shortCode); err != nil {
		logger.Error("Error deleting URL from database",
			zap.String("short_code", shortCode),
			zap.Error(err))
		return fmt.Errorf("error deleting URL: %w", err)
	}

	ctx := context.Background()
	if err := s.cacheRepo.Delete(ctx, shortCode); err != nil {
		logger.Error("Error removing URL from cache",
			zap.String("short_code", shortCode),
			zap.Error(err))
		return fmt.Errorf("error removing from cache: %w", err)
	}

	middleware.IncrementURLDelete()

	logger.Info("URL deleted successfully",
		zap.String("short_code", shortCode))

	return nil
}
