package repository_test

import (
	"errors"
	"testing"
	"time"
	"tiny_url/internal/apperrors"
	"tiny_url/internal/database"
	"tiny_url/internal/models"
	"tiny_url/internal/repository"
)

type mockPostgresDB struct {
	saveURLFunc           func(*models.URL) error
	getURLByShortCodeFunc func(string) (*models.URL, error)
	softDeleteURLFunc     func(string) error
}

var _ database.PostgresDBInterface = (*mockPostgresDB)(nil)

func (m *mockPostgresDB) SaveURL(url *models.URL) error {
	if m.saveURLFunc != nil {
		return m.saveURLFunc(url)
	}
	return nil
}

func (m *mockPostgresDB) GetURLByShortCode(shortCode string) (*models.URL, error) {
	if m.getURLByShortCodeFunc != nil {
		return m.getURLByShortCodeFunc(shortCode)
	}
	return nil, apperrors.ErrURLNotFound
}

func (m *mockPostgresDB) SoftDeleteURL(shortCode string) error {
	if m.softDeleteURLFunc != nil {
		return m.softDeleteURLFunc(shortCode)
	}
	return nil
}

func (m *mockPostgresDB) Close() error {
	return nil
}

func TestNewPostgresRepository(t *testing.T) {
	mockDB := &mockPostgresDB{}
	repo := repository.NewPostgresRepository(mockDB)

	if repo == nil {
		t.Error("NewPostgresRepository() returned nil")
	}
}

func TestPostgresRepository_Save(t *testing.T) {
	url := &models.URL{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	mockDB := &mockPostgresDB{
		saveURLFunc: func(u *models.URL) error {
			u.ID = 1
			return nil
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	err := repo.Save(url)

	if err != nil {
		t.Errorf("Save() error = %v", err)
	}

	if url.ID != 1 {
		t.Errorf("URL.ID = %v, want %v", url.ID, 1)
	}
}

func TestPostgresRepository_Save_Error(t *testing.T) {
	url := &models.URL{
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
	}

	mockDB := &mockPostgresDB{
		saveURLFunc: func(u *models.URL) error {
			return errors.New("database error")
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	err := repo.Save(url)

	if err == nil {
		t.Error("Expected error from Save()")
	}
}

func TestPostgresRepository_GetByShortCode(t *testing.T) {
	expectedURL := &models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
	}

	mockDB := &mockPostgresDB{
		getURLByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			if shortCode == "abc123" {
				return expectedURL, nil
			}
			return nil, apperrors.ErrURLNotFound
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	url, err := repo.GetByShortCode("abc123")

	if err != nil {
		t.Errorf("GetByShortCode() error = %v", err)
	}

	if url.ID != expectedURL.ID {
		t.Errorf("URL.ID = %v, want %v", url.ID, expectedURL.ID)
	}

	if url.ShortCode != expectedURL.ShortCode {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, expectedURL.ShortCode)
	}
}

func TestPostgresRepository_GetByShortCode_NotFound(t *testing.T) {
	mockDB := &mockPostgresDB{
		getURLByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, apperrors.ErrURLNotFound
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	url, err := repo.GetByShortCode("notfound")

	if url != nil {
		t.Error("Expected nil URL for not found")
	}

	if !errors.Is(err, apperrors.ErrURLNotFound) {
		t.Errorf("Expected ErrURLNotFound, got %v", err)
	}
}

func TestPostgresRepository_GetByShortCode_Error(t *testing.T) {
	mockDB := &mockPostgresDB{
		getURLByShortCodeFunc: func(shortCode string) (*models.URL, error) {
			return nil, errors.New("database error")
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	url, err := repo.GetByShortCode("abc123")

	if url != nil {
		t.Error("Expected nil URL on error")
	}

	if err == nil {
		t.Error("Expected error from GetByShortCode")
	}
}

func TestPostgresRepository_SoftDelete(t *testing.T) {
	mockDB := &mockPostgresDB{
		softDeleteURLFunc: func(shortCode string) error {
			if shortCode == "abc123" {
				return nil
			}
			return apperrors.ErrURLNotFound
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	err := repo.SoftDelete("abc123")

	if err != nil {
		t.Errorf("SoftDelete() error = %v", err)
	}
}

func TestPostgresRepository_SoftDelete_NotFound(t *testing.T) {
	mockDB := &mockPostgresDB{
		softDeleteURLFunc: func(shortCode string) error {
			return apperrors.ErrURLNotFound
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	err := repo.SoftDelete("notfound")

	if !errors.Is(err, apperrors.ErrURLNotFound) {
		t.Errorf("Expected ErrURLNotFound, got %v", err)
	}
}

func TestPostgresRepository_SoftDelete_Error(t *testing.T) {
	mockDB := &mockPostgresDB{
		softDeleteURLFunc: func(shortCode string) error {
			return errors.New("database error")
		},
	}

	repo := repository.NewPostgresRepository(mockDB)
	err := repo.SoftDelete("abc123")

	if err == nil {
		t.Error("Expected error from SoftDelete")
	}
}
