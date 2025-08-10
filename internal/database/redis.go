package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"tiny_url/internal/config"
	"tiny_url/internal/models"

	"github.com/redis/go-redis/v9"
)

type RedisCacheInterface interface {
	Set(ctx context.Context, key string, url *models.URL, expiration time.Duration) error
	Get(ctx context.Context, key string) (*models.URL, error)
	Delete(ctx context.Context, key string) error
	Close() error
}

type RedisCache struct {
	client *redis.Client
}

func NewRedis(cfg *config.Config) *RedisCache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
		Password: cfg.RedisPass,
		DB:       0,
	})

	return &RedisCache{client: rdb}
}

func (r *RedisCache) Set(ctx context.Context, key string, url *models.URL, expiration time.Duration) error {
	data, err := json.Marshal(url)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, key, data, expiration).Err()
}

func (r *RedisCache) Get(ctx context.Context, key string) (*models.URL, error) {
	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var url models.URL
	err = json.Unmarshal([]byte(data), &url)
	if err != nil {
		return nil, err
	}

	return &url, nil
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}
