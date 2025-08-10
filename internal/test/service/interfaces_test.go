package service_test

import (
	"testing"
	"tiny_url/internal/models"
	"tiny_url/internal/service"
)

func TestURLServiceInterface(t *testing.T) {
	var _ service.URLService = (*mockURLService)(nil)
}

type mockURLService struct{}

func (m *mockURLService) ShortenURL(originalURL string) (*models.ShortenResponse, error) {
	return nil, nil
}

func (m *mockURLService) GetOriginalURL(shortCode string) (*models.URL, error) {
	return nil, nil
}

func (m *mockURLService) DeleteURL(shortCode string) error {
	return nil
}
