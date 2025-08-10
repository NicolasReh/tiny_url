package models_test

import (
	"testing"
	"time"
	"tiny_url/internal/models"
)

func TestRedirectEvent(t *testing.T) {
	timestamp := time.Now()
	event := models.RedirectEvent{
		ShortCode: "abc123",
		UserAgent: "Mozilla/5.0",
		IP:        "192.168.1.1",
		Referer:   "https://google.com",
		Timestamp: timestamp,
	}

	if event.ShortCode != "abc123" {
		t.Errorf("RedirectEvent.ShortCode = %v, want %v", event.ShortCode, "abc123")
	}

	if event.UserAgent != "Mozilla/5.0" {
		t.Errorf("RedirectEvent.UserAgent = %v, want %v", event.UserAgent, "Mozilla/5.0")
	}

	if event.IP != "192.168.1.1" {
		t.Errorf("RedirectEvent.IP = %v, want %v", event.IP, "192.168.1.1")
	}

	if event.Referer != "https://google.com" {
		t.Errorf("RedirectEvent.Referer = %v, want %v", event.Referer, "https://google.com")
	}

	if !event.Timestamp.Equal(timestamp) {
		t.Errorf("RedirectEvent.Timestamp = %v, want %v", event.Timestamp, timestamp)
	}
}

func TestRedirectEventEmpty(t *testing.T) {
	event := models.RedirectEvent{}

	if event.ShortCode != "" {
		t.Errorf("RedirectEvent.ShortCode = %v, want empty string", event.ShortCode)
	}

	if event.UserAgent != "" {
		t.Errorf("RedirectEvent.UserAgent = %v, want empty string", event.UserAgent)
	}

	if event.IP != "" {
		t.Errorf("RedirectEvent.IP = %v, want empty string", event.IP)
	}

	if event.Referer != "" {
		t.Errorf("RedirectEvent.Referer = %v, want empty string", event.Referer)
	}
}

func TestURLStats(t *testing.T) {
	createdAt := time.Now()
	lastClick := time.Now().Add(1 * time.Hour)

	stats := models.URLStats{
		ShortCode:     "abc123",
		TotalClicks:   1000,
		UniqueClicks:  800,
		ClicksByDay:   map[string]int64{"2024-01-01": 100, "2024-01-02": 150},
		TopReferers:   map[string]int64{"https://google.com": 500, "https://twitter.com": 300},
		TopUserAgents: map[string]int64{"Chrome": 600, "Firefox": 400},
		CreatedAt:     createdAt,
		LastClick:     &lastClick,
	}

	if stats.ShortCode != "abc123" {
		t.Errorf("URLStats.ShortCode = %v, want %v", stats.ShortCode, "abc123")
	}

	if stats.TotalClicks != 1000 {
		t.Errorf("URLStats.TotalClicks = %v, want %v", stats.TotalClicks, 1000)
	}

	if stats.UniqueClicks != 800 {
		t.Errorf("URLStats.UniqueClicks = %v, want %v", stats.UniqueClicks, 800)
	}

	if len(stats.ClicksByDay) != 2 {
		t.Errorf("URLStats.ClicksByDay length = %v, want %v", len(stats.ClicksByDay), 2)
	}

	if stats.ClicksByDay["2024-01-01"] != 100 {
		t.Errorf("URLStats.ClicksByDay[2024-01-01] = %v, want %v", stats.ClicksByDay["2024-01-01"], 100)
	}

	if len(stats.TopReferers) != 2 {
		t.Errorf("URLStats.TopReferers length = %v, want %v", len(stats.TopReferers), 2)
	}

	if stats.TopReferers["https://google.com"] != 500 {
		t.Errorf("URLStats.TopReferers[google] = %v, want %v", stats.TopReferers["https://google.com"], 500)
	}

	if len(stats.TopUserAgents) != 2 {
		t.Errorf("URLStats.TopUserAgents length = %v, want %v", len(stats.TopUserAgents), 2)
	}

	if stats.TopUserAgents["Chrome"] != 600 {
		t.Errorf("URLStats.TopUserAgents[Chrome] = %v, want %v", stats.TopUserAgents["Chrome"], 600)
	}

	if !stats.CreatedAt.Equal(createdAt) {
		t.Errorf("URLStats.CreatedAt = %v, want %v", stats.CreatedAt, createdAt)
	}

	if stats.LastClick == nil || !stats.LastClick.Equal(lastClick) {
		t.Errorf("URLStats.LastClick = %v, want %v", stats.LastClick, &lastClick)
	}
}

func TestURLStatsWithNilLastClick(t *testing.T) {
	stats := models.URLStats{
		ShortCode:     "abc123",
		TotalClicks:   1000,
		UniqueClicks:  800,
		ClicksByDay:   make(map[string]int64),
		TopReferers:   make(map[string]int64),
		TopUserAgents: make(map[string]int64),
		CreatedAt:     time.Now(),
		LastClick:     nil,
	}

	if stats.LastClick != nil {
		t.Errorf("URLStats.LastClick = %v, want nil", stats.LastClick)
	}
}

func TestStatsRequest(t *testing.T) {
	from := time.Now()
	to := time.Now().Add(24 * time.Hour)

	req := models.StatsRequest{
		ShortCode:   "abc123",
		From:        &from,
		To:          &to,
		Granularity: "day",
	}

	if req.ShortCode != "abc123" {
		t.Errorf("StatsRequest.ShortCode = %v, want %v", req.ShortCode, "abc123")
	}

	if req.From == nil || !req.From.Equal(from) {
		t.Errorf("StatsRequest.From = %v, want %v", req.From, &from)
	}

	if req.To == nil || !req.To.Equal(to) {
		t.Errorf("StatsRequest.To = %v, want %v", req.To, &to)
	}

	if req.Granularity != "day" {
		t.Errorf("StatsRequest.Granularity = %v, want %v", req.Granularity, "day")
	}
}

func TestStatsRequestWithNilTimes(t *testing.T) {
	req := models.StatsRequest{
		ShortCode:   "abc123",
		From:        nil,
		To:          nil,
		Granularity: "",
	}

	if req.From != nil {
		t.Errorf("StatsRequest.From = %v, want nil", req.From)
	}

	if req.To != nil {
		t.Errorf("StatsRequest.To = %v, want nil", req.To)
	}

	if req.Granularity != "" {
		t.Errorf("StatsRequest.Granularity = %v, want empty string", req.Granularity)
	}
}
