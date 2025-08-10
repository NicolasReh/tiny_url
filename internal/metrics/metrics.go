package metrics

import (
	"time"
	"unicode/utf8"

	"github.com/prometheus/client_golang/prometheus"
)

// PostgresLatencySeconds measures the latency of Postgres operations in seconds.
// Label: op (save|get|delete)
var PostgresLatencySeconds = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "postgres_latency_seconds",
		Help:    "Latency of Postgres operations (seconds)",
		Buckets: []float64{0.001, 0.002, 0.005, 0.01, 0.02, 0.05, 0.1, 0.2, 0.5, 1, 2},
	},
	[]string{"op"},
)

// PostgresErrorsTotal counts Postgres errors by operation and error text (truncated).
// Labels: op, error
var PostgresErrorsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "postgres_errors_total",
		Help: "Total Postgres errors by operation and error message",
	},
	[]string{"op", "error"},
)

func init() {
	prometheus.MustRegister(PostgresLatencySeconds)
	prometheus.MustRegister(PostgresErrorsTotal)
}

// ObservePostgres records the elapsed time since start for the given operation.
func ObservePostgres(op string, start time.Time) {
	durationSeconds := time.Since(start).Seconds()
	PostgresLatencySeconds.WithLabelValues(op).Observe(durationSeconds)
}

// IncPostgresError increments the Postgres error counter with a truncated error string.
func IncPostgresError(op string, err error) {
	if err == nil {
		return
	}
	errStr := truncateUTF8(err.Error(), 120)
	PostgresErrorsTotal.WithLabelValues(op, errStr).Inc()
}

// Redis
var RedisLatencySeconds = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "redis_latency_seconds",
		Help:    "Latency of Redis operations (seconds)",
		Buckets: []float64{0.0005, 0.001, 0.002, 0.005, 0.01, 0.02, 0.05, 0.1},
	},
	[]string{"op"},
)

var RedisErrorsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "redis_errors_total",
		Help: "Total Redis errors by operation and error message",
	},
	[]string{"op", "error"},
)

// Kafka
var KafkaLatencySeconds = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "kafka_latency_seconds",
		Help:    "Latency of Kafka operations (seconds)",
		Buckets: []float64{0.001, 0.002, 0.005, 0.01, 0.02, 0.05, 0.1},
	},
	[]string{"op"},
)

var KafkaErrorsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "kafka_errors_total",
		Help: "Total Kafka errors by operation and error message",
	},
	[]string{"op", "error"},
)

// Influx
var InfluxErrorsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "influx_errors_total",
		Help: "Total Influx write errors",
	},
	[]string{"op", "error"},
)

func init() {
	prometheus.MustRegister(RedisLatencySeconds)
	prometheus.MustRegister(RedisErrorsTotal)
	prometheus.MustRegister(KafkaLatencySeconds)
	prometheus.MustRegister(KafkaErrorsTotal)
	prometheus.MustRegister(InfluxErrorsTotal)
}

func ObserveRedis(op string, start time.Time) {
	RedisLatencySeconds.WithLabelValues(op).Observe(time.Since(start).Seconds())
}

func IncRedisError(op string, err error) {
	if err == nil {
		return
	}
	RedisErrorsTotal.WithLabelValues(op, truncateUTF8(err.Error(), 120)).Inc()
}

func ObserveKafka(op string, start time.Time) {
	KafkaLatencySeconds.WithLabelValues(op).Observe(time.Since(start).Seconds())
}

func IncKafkaError(op string, err error) {
	if err == nil {
		return
	}
	KafkaErrorsTotal.WithLabelValues(op, truncateUTF8(err.Error(), 120)).Inc()
}

func IncInfluxError(op string, err error) {
	if err == nil {
		return
	}
	InfluxErrorsTotal.WithLabelValues(op, truncateUTF8(err.Error(), 120)).Inc()
}

// truncateUTF8 ensures we don't create huge label values.
func truncateUTF8(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	// Ensure valid UTF-8 truncation at rune boundary
	b := []byte(s)
	if len(b) <= max {
		return s
	}
	for max > 0 && !utf8.FullRune(b[:max]) {
		max--
	}
	if max <= 0 {
		return ""
	}
	return string(b[:max])
}
