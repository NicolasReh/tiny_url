package service

import "tiny_url/internal/models"

type URLService interface {
	ShortenURL(originalURL string) (*models.ShortenResponse, error)
	GetOriginalURL(shortCode string) (*models.URL, error)
	GetURLStats(shortCode string) (*models.URL, error)
	DeleteURL(shortCode string) error
}
