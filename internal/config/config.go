package config

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	BaseURL        string
	PostgresHost   string
	PostgresPort   string
	PostgresDB     string
	PostgresUser   string
	PostgresPass   string
	RedisHost      string
	RedisPort      string
	RedisPass      string
	CacheTTL       string
	APIKey         string
	KafkaBrokers   []string
	KafkaTopic     string
	KafkaGroupID   string
	KafkaDLQTopic  string
	InfluxURL      string
	InfluxToken    string
	InfluxOrg      string
	InfluxBucket   string
	AllowedDomains []string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	return &Config{
		Port:           getEnv("PORT", "3000"),
		BaseURL:        getEnv("BASE_URL", "https://me.li"),
		PostgresHost:   getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:   getEnv("POSTGRES_PORT", "5433"),
		PostgresDB:     getEnv("POSTGRES_DB", "tiny_url"),
		PostgresUser:   getEnv("POSTGRES_USER", "postgres"),
		PostgresPass:   getEnv("POSTGRES_PASSWORD", "password"),
		RedisHost:      getEnv("REDIS_HOST", "localhost"),
		RedisPort:      getEnv("REDIS_PORT", "6380"),
		RedisPass:      getEnv("REDIS_PASSWORD", ""),
		CacheTTL:       getEnv("CACHE_TTL", "24h"),
		APIKey:         getEnv("API_KEY", ""),
		KafkaBrokers:   []string{getEnv("KAFKA_BROKERS", "localhost:9092")},
		KafkaTopic:     getEnv("KAFKA_TOPIC", "url-redirects"),
		KafkaGroupID:   getEnv("KAFKA_GROUP_ID", "analytics-processor"),
		KafkaDLQTopic:  getEnv("KAFKA_DLQ_TOPIC", ""),
		InfluxURL:      getEnv("INFLUX_URL", "http://localhost:8086"),
		InfluxToken:    getEnv("INFLUX_TOKEN", ""),
		InfluxOrg:      getEnv("INFLUX_ORG", "tiny-url"),
		InfluxBucket:   getEnv("INFLUX_BUCKET", "url-stats"),
		AllowedDomains: parseCommaList(getEnv("ALLOWED_DOMAINS", "")),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *Config) GetCacheTTL() time.Duration {
	duration, err := time.ParseDuration(c.CacheTTL)
	if err != nil {
		log.Printf("Invalid CACHE_TTL format '%s', using default 24h", c.CacheTTL)
		return 24 * time.Hour
	}
	return duration
}

func parseCommaList(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func (c *Config) IsDomainAllowed(host string) bool {
	if len(c.AllowedDomains) == 0 {
		return true
	}
	host = strings.ToLower(host)
	for _, d := range c.AllowedDomains {
		d = strings.ToLower(strings.TrimSpace(d))
		if d == "" {
			continue
		}
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}
