# TinyURL Observability Stack

## Overview

The TinyURL service now includes a complete observability stack with metrics, logs, and traces visualization through Grafana.

## Components

### 1. Prometheus - Metrics Collection
- **Purpose**: Collect and store application metrics
- **Port**: 9090
- **Data**: HTTP request metrics, business metrics, cache performance
- **Access**: http://localhost:9090

### 2. Loki - Log Aggregation
- **Purpose**: Collect and store structured logs
- **Port**: 3100
- **Data**: JSON logs from Zap logger
- **Access**: Via Grafana Explore

### 3. Promtail - Log Collection
- **Purpose**: Collect logs from Docker containers
- **Port**: 9080
- **Features**: JSON parsing, label extraction, timestamp parsing

### 4. Jaeger - Distributed Tracing
- **Purpose**: Collect and visualize distributed traces
- **Port**: 16686 (UI), 14268 (Collector)
- **Data**: Trace spans and dependencies
- **Access**: http://localhost:16686

### 5. Grafana - Visualization
- **Purpose**: Unified dashboard for all observability data
- **Port**: 3001
- **Features**: Metrics, logs, and traces visualization
- **Access**: http://localhost:3001

## Dashboards

### 1. TinyURL Service Dashboard
- **Purpose**: Application metrics and performance
- **Panels**: HTTP requests, response times, business metrics, cache performance
- **Data Source**: Prometheus

### 2. TinyURL Logs & Traces Dashboard
- **Purpose**: Log analysis and trace visualization
- **Panels**: Application logs, error logs, HTTP requests, URL operations, cache operations
- **Data Sources**: Loki, Jaeger

## Log Queries

### Basic Log Queries
```logql
# All application logs
{job="tiny_url_app"}

# Error logs only
{job="tiny_url_app", level="error"}

# HTTP request logs
{job="tiny_url_app"} |= "HTTP request"

# URL operations
{job="tiny_url_app"} |= "URL"

# Cache operations
{job="tiny_url_app"} |= "cache"
```

### Advanced Log Queries
```logql
# Errors in the last 5 minutes
{job="tiny_url_app", level="error"} [5m]

# Logs with specific short code
{job="tiny_url_app"} |= "short_code=abc123"

# Logs with specific HTTP method
{job="tiny_url_app", method="POST"}

# Logs with specific status code
{job="tiny_url_app", status="500"}
```

## Metrics Queries

### HTTP Metrics
```promql
# Request rate
rate(http_requests_total[5m])

# Error rate
rate(http_requests_total{status=~"4..|5.."}[5m])

# Response time 95th percentile
histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))
```

### Business Metrics
```promql
# URL shortening rate
rate(url_shorten_total[5m])

# Cache hit rate
rate(cache_hit_total[5m]) / (rate(cache_hit_total[5m]) + rate(cache_miss_total[5m]))
```

## Usage

### Starting the Stack
```bash
# Start all services
make docker-up

# Or start specific services
docker compose up -d prometheus loki promtail jaeger grafana
```

### Accessing Dashboards
```bash
# Open Grafana
make grafana

# Open logs dashboard
make logs-dashboard

# Open Jaeger
make jaeger
```

### Viewing Logs
```bash
# View application logs
docker compose logs -f app

# View Loki logs
make loki-logs

# View Promtail logs
make promtail-logs
```

## Configuration Files

### Loki Configuration
- **File**: `loki-config.yaml`
- **Purpose**: Loki server configuration
- **Features**: In-memory storage, log retention settings

### Promtail Configuration
- **File**: `promtail-config.yaml`
- **Purpose**: Log collection and parsing
- **Features**: Docker log collection, JSON parsing, label extraction

### Grafana Datasources
- **File**: `grafana/provisioning/datasources/prometheus.yml`
- **Purpose**: Configure data sources for Grafana
- **Sources**: Prometheus, Loki, Jaeger

## Troubleshooting

### Logs Not Appearing
1. Check if Promtail is running: `docker compose ps promtail`
2. Verify log collection: `docker compose logs promtail`
3. Check Loki connectivity: `curl http://localhost:3100/ready`

### Metrics Not Showing
1. Check Prometheus targets: http://localhost:9090/targets
2. Verify metrics endpoint: `curl http://localhost:3000/metrics`
3. Check Prometheus logs: `docker compose logs prometheus`

### Traces Not Available
1. Check Jaeger status: http://localhost:16686
2. Verify collector: `curl http://localhost:14268/api/services`
3. Check Jaeger logs: `docker compose logs jaeger`

### Grafana Issues
1. Check datasources: http://localhost:3001/datasources
2. Verify connectivity: `docker compose logs grafana`
3. Check dashboard provisioning: `docker compose logs grafana | grep dashboard`

## Performance Considerations

### Log Retention
- Loki is configured with in-memory storage for development
- For production, consider persistent storage
- Adjust retention periods in `loki-config.yaml`

### Metrics Storage
- Prometheus uses local storage
- Consider remote storage for production
- Adjust scrape intervals based on needs

### Resource Usage
- Monitor container resource usage
- Adjust memory limits for production
- Consider scaling for high-traffic scenarios

## Production Deployment

### Persistent Storage
```yaml
volumes:
  loki_data:
    driver: local
  prometheus_data:
    driver: local
  grafana_data:
    driver: local
```

### Security
- Enable authentication for Grafana
- Use HTTPS for external access
- Implement proper network policies

### Monitoring
- Monitor the monitoring stack itself
- Set up alerts for stack health
- Regular backup of configurations 