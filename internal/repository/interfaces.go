package repository

import (
	"context"
	"time"
	"tiny_url/internal/models"
)

type URLRepository interface {
	Save(url *models.URL) error
	GetByShortCode(shortCode string) (*models.URL, error)
	IncrementClicks(shortCode string) error
	SoftDelete(shortCode string) error
}

type CacheRepository interface {
	Set(ctx context.Context, key string, url *models.URL, expiration time.Duration) error
	Get(ctx context.Context, key string) (*models.URL, error)
	Delete(ctx context.Context, key string) error
}
