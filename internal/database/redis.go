package database

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"tiny_url/internal/config"
	"tiny_url/internal/metrics"
	"tiny_url/internal/models"

	"github.com/redis/go-redis/v9"
)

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
	start := time.Now()
	defer metrics.ObserveRedis("set", start)
	data, err := json.Marshal(url)
	if err != nil {
		metrics.IncRedisError("set", err)
		return err
	}
	err = r.client.Set(ctx, key, data, expiration).Err()
	if err != nil {
		metrics.IncRedisError("set", err)
	}
	return err
}

func (r *RedisCache) Get(ctx context.Context, key string) (*models.URL, error) {
	start := time.Now()
	defer metrics.ObserveRedis("get", start)
	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err != redis.Nil {
			metrics.IncRedisError("get", err)
		}
		return nil, err
	}

	var url models.URL
	err = json.Unmarshal([]byte(data), &url)
	if err != nil {
		metrics.IncRedisError("get", err)
		return nil, err
	}

	return &url, nil
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	start := time.Now()
	defer metrics.ObserveRedis("del", start)
	err := r.client.Del(ctx, key).Err()
	if err != nil {
		metrics.IncRedisError("del", err)
	}
	return err
}

func (r *RedisCache) Close() error {
	return r.client.Close()
}
