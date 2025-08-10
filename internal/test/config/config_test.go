package config_test

import (
	"os"
	"testing"
	"time"
	"tiny_url/internal/config"
)

func TestLoad(t *testing.T) {
	cfg := config.Load()

	if cfg == nil {
		t.Fatal("config.Load() returned nil")
	}

	if cfg.Port == "" {
		t.Error("Port should have default value")
	}

	if cfg.BaseURL == "" {
		t.Error("BaseURL should have default value")
	}

	if cfg.PostgresHost == "" {
		t.Error("PostgresHost should have default value")
	}
}

func TestLoadWithEnvironmentVariables(t *testing.T) {
	oldPort := os.Getenv("PORT")
	oldBaseURL := os.Getenv("BASE_URL")
	oldAPIKey := os.Getenv("API_KEY")

	defer func() {
		os.Setenv("PORT", oldPort)
		os.Setenv("BASE_URL", oldBaseURL)
		os.Setenv("API_KEY", oldAPIKey)
	}()

	os.Setenv("PORT", "8080")
	os.Setenv("BASE_URL", "https://test.com")
	os.Setenv("API_KEY", "test-key-123")

	cfg := config.Load()

	if cfg.Port != "8080" {
		t.Errorf("Port = %v, want %v", cfg.Port, "8080")
	}

	if cfg.BaseURL != "https://test.com" {
		t.Errorf("BaseURL = %v, want %v", cfg.BaseURL, "https://test.com")
	}

	if cfg.APIKey != "test-key-123" {
		t.Errorf("APIKey = %v, want %v", cfg.APIKey, "test-key-123")
	}
}

func TestGetCacheTTL(t *testing.T) {
	tests := []struct {
		name     string
		cacheTTL string
		expected time.Duration
	}{
		{"valid_hours", "24h", 24 * time.Hour},
		{"valid_minutes", "30m", 30 * time.Minute},
		{"valid_seconds", "45s", 45 * time.Second},
		{"invalid_format", "invalid", 24 * time.Hour},
		{"empty_string", "", 24 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				CacheTTL: tt.cacheTTL,
			}

			result := cfg.GetCacheTTL()
			if result != tt.expected {
				t.Errorf("GetCacheTTL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestParseCommaListWithAllowedDomains(t *testing.T) {
	tests := []struct {
		name             string
		allowedDomains   string
		expectedCount    int
		expectedContains []string
	}{
		{"empty_string", "", 0, nil},
		{"single_domain", "example.com", 1, []string{"example.com"}},
		{"multiple_domains", "google.com,facebook.com,twitter.com", 3, []string{"google.com", "facebook.com", "twitter.com"}},
		{"domains_with_spaces", " google.com , facebook.com , twitter.com ", 3, []string{"google.com", "facebook.com", "twitter.com"}},
		{"domains_with_empty_parts", "google.com,,facebook.com", 2, []string{"google.com", "facebook.com"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldAllowedDomains := os.Getenv("ALLOWED_DOMAINS")
			defer os.Setenv("ALLOWED_DOMAINS", oldAllowedDomains)

			os.Setenv("ALLOWED_DOMAINS", tt.allowedDomains)

			cfg := config.Load()

			if len(cfg.AllowedDomains) != tt.expectedCount {
				t.Errorf("AllowedDomains length = %v, want %v", len(cfg.AllowedDomains), tt.expectedCount)
			}

			for _, expected := range tt.expectedContains {
				found := false
				for _, domain := range cfg.AllowedDomains {
					if domain == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("AllowedDomains should contain %v", expected)
				}
			}
		})
	}
}

func TestIsDomainAllowed(t *testing.T) {
	tests := []struct {
		name           string
		allowedDomains []string
		host           string
		expected       bool
	}{
		{"empty_allowed_list", []string{}, "example.com", true},
		{"nil_allowed_list", nil, "example.com", true},
		{"exact_match", []string{"example.com"}, "example.com", true},
		{"subdomain_match", []string{"example.com"}, "sub.example.com", true},
		{"multiple_subdomain_match", []string{"example.com"}, "deep.sub.example.com", true},
		{"no_match", []string{"example.com"}, "different.com", false},
		{"case_insensitive_match", []string{"Example.COM"}, "example.com", true},
		{"case_insensitive_host", []string{"example.com"}, "EXAMPLE.COM", true},
		{"multiple_domains_match", []string{"google.com", "facebook.com"}, "facebook.com", true},
		{"multiple_domains_no_match", []string{"google.com", "facebook.com"}, "twitter.com", false},
		{"partial_match_should_fail", []string{"example.com"}, "notexample.com", false},
		{"empty_domain_in_list", []string{"", "example.com"}, "example.com", true},
		{"whitespace_in_domain", []string{" example.com "}, "example.com", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				AllowedDomains: tt.allowedDomains,
			}

			result := cfg.IsDomainAllowed(tt.host)
			if result != tt.expected {
				t.Errorf("IsDomainAllowed(%v) = %v, want %v", tt.host, result, tt.expected)
			}
		})
	}
}

func TestDefaultValues(t *testing.T) {
	oldEnvVars := make(map[string]string)
	envVars := []string{
		"PORT", "BASE_URL", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_DB",
		"POSTGRES_USER", "POSTGRES_PASSWORD", "REDIS_HOST", "REDIS_PORT",
		"REDIS_PASSWORD", "CACHE_TTL", "API_KEY", "KAFKA_BROKERS",
		"KAFKA_TOPIC", "KAFKA_GROUP_ID", "KAFKA_DLQ_TOPIC", "INFLUX_URL",
		"INFLUX_TOKEN", "INFLUX_ORG", "INFLUX_BUCKET", "ALLOWED_DOMAINS",
	}

	for _, env := range envVars {
		oldEnvVars[env] = os.Getenv(env)
		os.Unsetenv(env)
	}

	defer func() {
		for env, val := range oldEnvVars {
			os.Setenv(env, val)
		}
	}()

	cfg := config.Load()

	expectedDefaults := map[string]string{
		"Port":         "3000",
		"BaseURL":      "https://me.li",
		"PostgresHost": "localhost",
		"PostgresPort": "5433",
		"PostgresDB":   "tiny_url",
		"PostgresUser": "postgres",
		"PostgresPass": "password",
		"RedisHost":    "localhost",
		"RedisPort":    "6380",
		"CacheTTL":     "24h",
		"KafkaTopic":   "url-redirects",
		"KafkaGroupID": "analytics-processor",
		"InfluxURL":    "http://localhost:8086",
		"InfluxOrg":    "tiny-url",
		"InfluxBucket": "url-stats",
	}

	if cfg.Port != expectedDefaults["Port"] {
		t.Errorf("Default Port = %v, want %v", cfg.Port, expectedDefaults["Port"])
	}

	if cfg.BaseURL != expectedDefaults["BaseURL"] {
		t.Errorf("Default BaseURL = %v, want %v", cfg.BaseURL, expectedDefaults["BaseURL"])
	}

	if cfg.PostgresHost != expectedDefaults["PostgresHost"] {
		t.Errorf("Default PostgresHost = %v, want %v", cfg.PostgresHost, expectedDefaults["PostgresHost"])
	}

	if cfg.PostgresPort != expectedDefaults["PostgresPort"] {
		t.Errorf("Default PostgresPort = %v, want %v", cfg.PostgresPort, expectedDefaults["PostgresPort"])
	}

	if cfg.PostgresDB != expectedDefaults["PostgresDB"] {
		t.Errorf("Default PostgresDB = %v, want %v", cfg.PostgresDB, expectedDefaults["PostgresDB"])
	}

	if cfg.RedisPass != "" {
		t.Errorf("Default RedisPass should be empty, got %v", cfg.RedisPass)
	}

	if cfg.APIKey != "" {
		t.Errorf("Default APIKey should be empty, got %v", cfg.APIKey)
	}

	if len(cfg.KafkaBrokers) != 1 || cfg.KafkaBrokers[0] != "localhost:9092" {
		t.Errorf("Default KafkaBrokers = %v, want [localhost:9092]", cfg.KafkaBrokers)
	}

	if cfg.KafkaDLQTopic != "" {
		t.Errorf("Default KafkaDLQTopic should be empty, got %v", cfg.KafkaDLQTopic)
	}

	if cfg.InfluxToken != "" {
		t.Errorf("Default InfluxToken should be empty, got %v", cfg.InfluxToken)
	}

	if len(cfg.AllowedDomains) != 0 {
		t.Errorf("Default AllowedDomains should be empty, got %v", cfg.AllowedDomains)
	}
}
