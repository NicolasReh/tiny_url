package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"
	"tiny_url/internal/database"
	"tiny_url/internal/models"
	"tiny_url/internal/repository"

	"github.com/redis/go-redis/v9"
)

type mockRedisCache struct {
	setFunc    func(context.Context, string, *models.URL, time.Duration) error
	getFunc    func(context.Context, string) (*models.URL, error)
	deleteFunc func(context.Context, string) error
}

var _ database.RedisCacheInterface = (*mockRedisCache)(nil)

func (m *mockRedisCache) Set(ctx context.Context, key string, url *models.URL, expiration time.Duration) error {
	if m.setFunc != nil {
		return m.setFunc(ctx, key, url, expiration)
	}
	return nil
}

func (m *mockRedisCache) Get(ctx context.Context, key string) (*models.URL, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, key)
	}
	return nil, redis.Nil
}

func (m *mockRedisCache) Delete(ctx context.Context, key string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, key)
	}
	return nil
}

func (m *mockRedisCache) Close() error {
	return nil
}

func TestNewRedisRepository(t *testing.T) {
	mockCache := &mockRedisCache{}
	repo := repository.NewRedisRepository(mockCache)

	if repo == nil {
		t.Error("NewRedisRepository() returned nil")
	}
}

func TestRedisRepository_Set(t *testing.T) {
	url := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	setCalled := false
	mockCache := &mockRedisCache{
		setFunc: func(ctx context.Context, key string, u *models.URL, expiration time.Duration) error {
			setCalled = true
			if key != "abc123" {
				t.Errorf("Expected key abc123, got %v", key)
			}
			if u.ShortCode != "abc123" {
				t.Errorf("Expected ShortCode abc123, got %v", u.ShortCode)
			}
			if expiration != time.Hour {
				t.Errorf("Expected expiration 1h, got %v", expiration)
			}
			return nil
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	err := repo.Set(context.Background(), "abc123", url, time.Hour)

	if err != nil {
		t.Errorf("Set() error = %v", err)
	}

	if !setCalled {
		t.Error("Set() was not called on underlying cache")
	}
}

func TestRedisRepository_Set_Error(t *testing.T) {
	url := &models.URL{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	}

	mockCache := &mockRedisCache{
		setFunc: func(ctx context.Context, key string, u *models.URL, expiration time.Duration) error {
			return errors.New("redis error")
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	err := repo.Set(context.Background(), "abc123", url, time.Hour)

	if err == nil {
		t.Error("Expected error from Set()")
	}
}

func TestRedisRepository_Get(t *testing.T) {
	expectedURL := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	getCalled := false
	mockCache := &mockRedisCache{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			getCalled = true
			if key != "abc123" {
				t.Errorf("Expected key abc123, got %v", key)
			}
			return expectedURL, nil
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	url, err := repo.Get(context.Background(), "abc123")

	if err != nil {
		t.Errorf("Get() error = %v", err)
	}

	if !getCalled {
		t.Error("Get() was not called on underlying cache")
	}

	if url.ShortCode != expectedURL.ShortCode {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, expectedURL.ShortCode)
	}
}

func TestRedisRepository_Get_NotFound(t *testing.T) {
	mockCache := &mockRedisCache{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			return nil, redis.Nil
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	url, err := repo.Get(context.Background(), "notfound")

	if url != nil {
		t.Error("Expected nil URL for not found")
	}

	if err != redis.Nil {
		t.Errorf("Expected redis.Nil, got %v", err)
	}
}

func TestRedisRepository_Get_Error(t *testing.T) {
	mockCache := &mockRedisCache{
		getFunc: func(ctx context.Context, key string) (*models.URL, error) {
			return nil, errors.New("redis error")
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	url, err := repo.Get(context.Background(), "abc123")

	if url != nil {
		t.Error("Expected nil URL on error")
	}

	if err == nil {
		t.Error("Expected error from Get")
	}
}

func TestRedisRepository_Delete(t *testing.T) {
	deleteCalled := false
	mockCache := &mockRedisCache{
		deleteFunc: func(ctx context.Context, key string) error {
			deleteCalled = true
			if key != "abc123" {
				t.Errorf("Expected key abc123, got %v", key)
			}
			return nil
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	err := repo.Delete(context.Background(), "abc123")

	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}

	if !deleteCalled {
		t.Error("Delete() was not called on underlying cache")
	}
}

func TestRedisRepository_Delete_Error(t *testing.T) {
	mockCache := &mockRedisCache{
		deleteFunc: func(ctx context.Context, key string) error {
			return errors.New("redis error")
		},
	}

	repo := repository.NewRedisRepository(mockCache)
	err := repo.Delete(context.Background(), "abc123")

	if err == nil {
		t.Error("Expected error from Delete")
	}
}
