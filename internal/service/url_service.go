package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"

	"tiny_url/internal/apperrors"
	"tiny_url/internal/config"
	"tiny_url/internal/models"
	"tiny_url/internal/repository"
	"tiny_url/internal/utils"

	"github.com/redis/go-redis/v9"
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
	if _, err := url.ParseRequestURI(originalURL); err != nil {
		return nil, apperrors.ErrInvalidURL
	}

	parsed, _ := url.Parse(originalURL)
	if parsed == nil || parsed.Host == "" {
		return nil, apperrors.ErrInvalidURL
	}
	if !s.config.IsDomainAllowed(parsed.Host) {
		return nil, apperrors.ErrDomainNotAllowed
	}

	var shortCode string
	var err error
	for {
		shortCode, err = utils.GenerateShortCode(6)
		if err != nil {
			return nil, fmt.Errorf("error generating short code: %w", err)
		}

		_, err = s.urlRepo.GetByShortCode(shortCode)
		if err == sql.ErrNoRows || errors.Is(err, apperrors.ErrURLNotFound) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error verifying short code: %w", err)
		}
	}

	urlModel := &models.URL{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
	}

	if err := s.urlRepo.Save(urlModel); err != nil {
		return nil, fmt.Errorf("error saving URL: %w", err)
	}

	ctx := context.Background()
	s.cacheRepo.Set(ctx, shortCode, urlModel, s.config.GetCacheTTL())

	shortURL := fmt.Sprintf("%s/%s", s.config.BaseURL, shortCode)

	return &models.ShortenResponse{
		ShortURL:    shortURL,
		OriginalURL: originalURL,
		ShortCode:   shortCode,
	}, nil
}

func (s *urlService) GetOriginalURL(shortCode string) (*models.URL, error) {
	ctx := context.Background()
	var urlModel *models.URL
	var err error

	urlModel, err = s.cacheRepo.Get(ctx, shortCode)
	if err == redis.Nil {
		urlModel, err = s.urlRepo.GetByShortCode(shortCode)
		if err == sql.ErrNoRows || errors.Is(err, apperrors.ErrURLNotFound) {
			return nil, apperrors.ErrURLNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("error searching URL: %w", err)
		}

		s.cacheRepo.Set(ctx, shortCode, urlModel, s.config.GetCacheTTL())
	} else if err != nil {
		urlModel, err = s.urlRepo.GetByShortCode(shortCode)
		if err == sql.ErrNoRows || errors.Is(err, apperrors.ErrURLNotFound) {
			return nil, apperrors.ErrURLNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("error searching URL: %w", err)
		}
	}

	return urlModel, nil
}

func (s *urlService) DeleteURL(shortCode string) error {
	if err := s.urlRepo.SoftDelete(shortCode); err != nil {
		if err == sql.ErrNoRows || errors.Is(err, apperrors.ErrURLNotFound) {
			return apperrors.ErrURLNotFound
		}
		return fmt.Errorf("error deleting URL: %w", err)
	}

	ctx := context.Background()
	if err := s.cacheRepo.Delete(ctx, shortCode); err != nil {
		return fmt.Errorf("error removing from cache: %w", err)
	}

	return nil
}
