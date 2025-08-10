package models_test

import (
	"testing"
	"time"
	"tiny_url/internal/models"
)

func TestURL(t *testing.T) {
	now := time.Now()
	deletedAt := time.Now().Add(1 * time.Hour)

	url := models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   now,
		DeletedAt:   &deletedAt,
	}

	if url.ID != 1 {
		t.Errorf("URL.ID = %v, want %v", url.ID, 1)
	}

	if url.ShortCode != "abc123" {
		t.Errorf("URL.ShortCode = %v, want %v", url.ShortCode, "abc123")
	}

	if url.OriginalURL != "https://example.com" {
		t.Errorf("URL.OriginalURL = %v, want %v", url.OriginalURL, "https://example.com")
	}

	if !url.CreatedAt.Equal(now) {
		t.Errorf("URL.CreatedAt = %v, want %v", url.CreatedAt, now)
	}

	if url.DeletedAt == nil || !url.DeletedAt.Equal(deletedAt) {
		t.Errorf("URL.DeletedAt = %v, want %v", url.DeletedAt, &deletedAt)
	}
}

func TestURLWithNilDeletedAt(t *testing.T) {
	url := models.URL{
		ID:          1,
		ShortCode:   "abc123",
		OriginalURL: "https://example.com",
		CreatedAt:   time.Now(),
		DeletedAt:   nil,
	}

	if url.DeletedAt != nil {
		t.Errorf("URL.DeletedAt = %v, want nil", url.DeletedAt)
	}
}

func TestShortenRequest(t *testing.T) {
	req := models.ShortenRequest{
		URL: "https://example.com",
	}

	if req.URL != "https://example.com" {
		t.Errorf("ShortenRequest.URL = %v, want %v", req.URL, "https://example.com")
	}
}

func TestShortenRequestEmpty(t *testing.T) {
	req := models.ShortenRequest{}

	if req.URL != "" {
		t.Errorf("ShortenRequest.URL = %v, want empty string", req.URL)
	}
}

func TestShortenResponse(t *testing.T) {
	resp := models.ShortenResponse{
		ShortURL:    "https://me.li/abc123",
		OriginalURL: "https://example.com",
		ShortCode:   "abc123",
	}

	if resp.ShortURL != "https://me.li/abc123" {
		t.Errorf("ShortenResponse.ShortURL = %v, want %v", resp.ShortURL, "https://me.li/abc123")
	}

	if resp.OriginalURL != "https://example.com" {
		t.Errorf("ShortenResponse.OriginalURL = %v, want %v", resp.OriginalURL, "https://example.com")
	}

	if resp.ShortCode != "abc123" {
		t.Errorf("ShortenResponse.ShortCode = %v, want %v", resp.ShortCode, "abc123")
	}
}
