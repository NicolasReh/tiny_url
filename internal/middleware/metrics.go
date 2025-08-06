package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	urlShortenCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "url_shorten_total",
			Help: "Total number of URLs shortened",
		},
	)

	urlRedirectCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "url_redirect_total",
			Help: "Total number of URL redirects",
		},
	)

	urlDeleteCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "url_delete_total",
			Help: "Total number of URLs deleted",
		},
	)

	cacheHitCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_hit_total",
			Help: "Total number of cache hits",
		},
	)

	cacheMissCounter = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "cache_miss_total",
			Help: "Total number of cache misses",
		},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
	prometheus.MustRegister(urlShortenCounter)
	prometheus.MustRegister(urlRedirectCounter)
	prometheus.MustRegister(urlDeleteCounter)
	prometheus.MustRegister(cacheHitCounter)
	prometheus.MustRegister(cacheMissCounter)
}

func PrometheusMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Response().StatusCode())
		method := c.Method()

		endpoint := c.Route().Path
		if endpoint == "" {
			endpoint = c.Path()
		}

		httpRequestsTotal.WithLabelValues(method, endpoint, status).Inc()
		httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration)

		return err
	}
}

func MetricsHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")

		registry := prometheus.NewRegistry()
		registry.MustRegister(httpRequestsTotal)
		registry.MustRegister(httpRequestDuration)
		registry.MustRegister(urlShortenCounter)
		registry.MustRegister(urlRedirectCounter)
		registry.MustRegister(urlDeleteCounter)
		registry.MustRegister(cacheHitCounter)
		registry.MustRegister(cacheMissCounter)

		metrics, err := registry.Gather()
		if err != nil {
			return c.Status(500).SendString("Error gathering metrics")
		}

		var result string
		for _, mf := range metrics {
			result += mf.String() + "\n"
		}

		return c.SendString(result)
	}
}

func IncrementURLShorten() {
	urlShortenCounter.Inc()
}

func IncrementURLRedirect() {
	urlRedirectCounter.Inc()
}

func IncrementURLDelete() {
	urlDeleteCounter.Inc()
}

func IncrementCacheHit() {
	cacheHitCounter.Inc()
}

func IncrementCacheMiss() {
	cacheMissCounter.Inc()
}
