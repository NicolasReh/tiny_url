# Grafana Setup for TinyURL Service

## Overview

Grafana provides beautiful dashboards for visualizing the metrics from your TinyURL service. It connects to Prometheus to display real-time data.

## Quick Start

1. **Start all services:**
   ```bash
   make docker-up
   ```

2. **Access Grafana:**
   - URL: http://localhost:3001
   - Username: `admin`
   - Password: `admin`

3. **Dashboard:**
   The TinyURL Service dashboard will be automatically loaded with all metrics.

## Dashboard Panels

### HTTP Metrics
- **HTTP Request Rate** - Requests per second across all endpoints
- **Response Time (95th percentile)** - 95th percentile response time

### Business Metrics
- **URL Shortening Rate** - URLs shortened per second
- **URL Redirect Rate** - URL redirects per second  
- **URL Delete Rate** - URLs deleted per second

### Cache Performance
- **Cache Hit Rate** - Percentage of cache hits vs misses

### Total Counters
- **Total URLs Shortened** - Cumulative count
- **Total URL Redirects** - Cumulative count
- **Total URLs Deleted** - Cumulative count
- **Cache Hit Rate** - Current cache hit percentage

## Customization

### Adding New Panels

1. Go to the dashboard in Grafana
2. Click "Add panel"
3. Select "Add a new panel"
4. Choose "Prometheus" as data source
5. Write your PromQL query

### Example Queries

**Error Rate:**
```
rate(http_requests_total{status=~"4..|5.."}[5m])
```

**Success Rate:**
```
rate(http_requests_total{status=~"2.."}[5m])
```

**Endpoint-specific metrics:**
```
rate(http_requests_total{endpoint="/api/v1/shorten"}[5m])
```

## Configuration Files

### Datasource Configuration
- File: `grafana/provisioning/datasources/prometheus.yml`
- Automatically configures Prometheus as the default data source

### Dashboard Configuration
- File: `grafana/provisioning/dashboards/dashboard.yml`
- Automatically loads the TinyURL dashboard

### Dashboard JSON
- File: `grafana/dashboards/tiny_url_dashboard.json`
- Contains the complete dashboard definition

## Troubleshooting

### Grafana not loading dashboard
1. Check if Prometheus is running: `docker compose ps`
2. Verify Prometheus data source in Grafana
3. Check logs: `docker compose logs grafana`

### No metrics showing
1. Verify the app is generating metrics: `curl http://localhost:3000/metrics`
2. Check Prometheus targets: http://localhost:9090/targets
3. Verify Prometheus is scraping the app

### Access issues
1. Default credentials: admin/admin
2. Check if port 3001 is available
3. Verify Grafana container is running: `docker compose ps grafana`

## Advanced Configuration

### Custom Dashboards
1. Create dashboard in Grafana UI
2. Export as JSON
3. Save to `grafana/dashboards/`
4. Restart Grafana container

### Alerts
1. Create alert rules in Grafana
2. Configure notification channels
3. Set up alert thresholds

### Users and Permissions
1. Access Grafana admin panel
2. Create new users
3. Set appropriate permissions
4. Configure LDAP if needed 