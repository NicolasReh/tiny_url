package models

import "time"

type RedirectEvent struct {
	ShortCode string    `json:"short_code"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	Referer   string    `json:"referer"`
	Timestamp time.Time `json:"timestamp"`
}

type URLStats struct {
	ShortCode       string           `json:"short_code"`
	TotalClicks     int64            `json:"total_clicks"`
	UniqueClicks    int64            `json:"unique_clicks"`
	ClicksByDay     map[string]int64 `json:"clicks_by_day"`
	ClicksByCountry map[string]int64 `json:"clicks_by_country"`
	TopReferers     map[string]int64 `json:"top_referers"`
	TopUserAgents   map[string]int64 `json:"top_user_agents"`
	CreatedAt       time.Time        `json:"created_at"`
	LastClick       *time.Time       `json:"last_click,omitempty"`
}

type StatsRequest struct {
	ShortCode   string     `json:"short_code"`
	From        *time.Time `json:"from,omitempty"`
	To          *time.Time `json:"to,omitempty"`
	Granularity string     `json:"granularity,omitempty"`
}
