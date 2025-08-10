package repository

import (
	"context"
	"time"
	"tiny_url/internal/database"
	"tiny_url/internal/models"
)

type redisRepository struct {
	cache database.RedisCacheInterface
}

func NewRedisRepository(cache database.RedisCacheInterface) CacheRepository {
	return &redisRepository{cache: cache}
}

func (r *redisRepository) Set(ctx context.Context, key string, url *models.URL, expiration time.Duration) error {
	return r.cache.Set(ctx, key, url, expiration)
}

func (r *redisRepository) Get(ctx context.Context, key string) (*models.URL, error) {
	return r.cache.Get(ctx, key)
}

func (r *redisRepository) Delete(ctx context.Context, key string) error {
	return r.cache.Delete(ctx, key)
}
