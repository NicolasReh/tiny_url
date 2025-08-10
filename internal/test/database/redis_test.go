package database_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"
	"tiny_url/internal/config"
	"tiny_url/internal/database"
	"tiny_url/internal/models"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestNewRedis(t *testing.T) {
	cfg := &config.Config{
		RedisHost: "localhost",
		RedisPort: "6379",
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	if cache == nil {
		t.Error("NewRedis() returned nil")
	}
}

func TestRedisCache_Set(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	url := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	err = cache.Set(ctx, "abc123", url, time.Hour)
	if err != nil {
		t.Errorf("Set() error = %v", err)
	}

	exists := mr.Exists("abc123")
	if !exists {
		t.Error("Key should exist in Redis")
	}
}

func TestRedisCache_Get(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	originalURL := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	data, _ := json.Marshal(originalURL)
	mr.Set("abc123", string(data))

	retrievedURL, err := cache.Get(ctx, "abc123")
	if err != nil {
		t.Errorf("Get() error = %v", err)
	}

	if retrievedURL.ShortCode != originalURL.ShortCode {
		t.Errorf("ShortCode = %v, want %v", retrievedURL.ShortCode, originalURL.ShortCode)
	}

	if retrievedURL.OriginalURL != originalURL.OriginalURL {
		t.Errorf("OriginalURL = %v, want %v", retrievedURL.OriginalURL, originalURL.OriginalURL)
	}
}

func TestRedisCache_Get_NotFound(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	_, err = cache.Get(ctx, "notfound")
	if err == nil {
		t.Error("Expected error for non-existent key")
	}

	if err != redis.Nil {
		t.Errorf("Expected redis.Nil error, got %v", err)
	}
}

func TestRedisCache_Get_InvalidJSON(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	mr.Set("invalid", "invalid json")

	_, err = cache.Get(ctx, "invalid")
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestRedisCache_Delete(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	mr.Set("abc123", "some data")

	err = cache.Delete(ctx, "abc123")
	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}

	exists := mr.Exists("abc123")
	if exists {
		t.Error("Key should not exist after deletion")
	}
}

func TestRedisCache_Delete_NotFound(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	err = cache.Delete(ctx, "notfound")
	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}
}

func TestRedisCache_SetGetDeleteIntegration(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()

	cfg := &config.Config{
		RedisHost: mr.Host(),
		RedisPort: mr.Port(),
		RedisPass: "",
	}

	cache := database.NewRedis(cfg)
	ctx := context.Background()

	url := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	err = cache.Set(ctx, "abc123", url, time.Hour)
	if err != nil {
		t.Errorf("Set() error = %v", err)
	}

	retrievedURL, err := cache.Get(ctx, "abc123")
	if err != nil {
		t.Errorf("Get() error = %v", err)
	}

	if retrievedURL.ShortCode != url.ShortCode {
		t.Errorf("ShortCode mismatch after round trip")
	}

	err = cache.Delete(ctx, "abc123")
	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}

	_, err = cache.Get(ctx, "abc123")
	if err == nil {
		t.Error("Expected error after deletion")
	}
}
