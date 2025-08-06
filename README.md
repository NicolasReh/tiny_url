# TinyURL Service

A simple URL shortener service developed in Go using the Fiber framework, with Redis as cache and PostgreSQL for persistence.

## Features

- ✅ URL shortening to `https://me.li/XXYYZZ` format
- ✅ Redirection from short URLs to original URLs
- ✅ Redis cache for high performance
- ✅ PostgreSQL persistence
- ✅ REST API with Fiber
- ✅ API Key authentication for protected endpoints
- ✅ Fully dockerized
- ✅ Click counter
- ✅ URL statistics
- ✅ Soft delete functionality

## Project Structure

```
tiny_url/
├── cmd/
│   └── server/      # Main application entry point
├── internal/
│   ├── config/      # Application configuration
│   ├── database/    # PostgreSQL and Redis connections
│   ├── handlers/    # HTTP controllers
│   ├── models/      # Data models
│   ├── repository/  # Repository interfaces and implementations
│   ├── service/     # Business logic layer
│   └── utils/       # Utilities (short code generator)
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md
```

## Installation and Configuration

### Prerequisites

- Go 1.21+
- Docker and Docker Compose
- Make (optional)

### Environment Variables

Copy the `.env.example` file to `.env` and adjust the variables according to your environment:

```bash
# API Key for protected endpoints (create and delete)
API_KEY=your-secret-api-key-here

# Cache TTL examples:
# 30 minutes
CACHE_TTL=30m

# 2 hours
CACHE_TTL=2h

# 1 day (default)
CACHE_TTL=24h

# 1 week  
CACHE_TTL=168h

# No cache (use with caution)
CACHE_TTL=0s
```

### Local Development

```bash
# Using Makefile
make dev

# Or manually
docker compose up -d postgres redis
go mod tidy
go run main.go
```

### Docker Deployment

```bash
# Start all services
make docker-up

# Or manually
docker compose up -d
```

## Authentication

The service uses API Key authentication for protected endpoints. Set the `API_KEY` environment variable to enable authentication.

**Protected Endpoints:**
- `POST /api/v1/shorten` - Create short URL
- `DELETE /api/v1/delete/:code` - Delete URL

**Public Endpoints:**
- `GET /:code` - Redirect to original URL
- `GET /api/v1/stats/:code` - Get URL statistics
- `GET /health` - Health check

**Usage:**
```bash
curl -H "Authorization: Bearer your-api-key-here" \
  -X POST http://localhost:3000/api/v1/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://example.com"}'
```

## API Endpoints

### 1. Shorten URL

**POST** `/api/v1/shorten`

**Authentication:** Required (API Key)

```bash
curl -X POST http://localhost:3000/api/v1/shorten \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-api-key-here" \
  -d '{"url": "https://www.example.com/very/long/url"}'
```

**Response:**
```json
{
  "short_url": "https://me.li/aBc123",
  "original_url": "https://www.example.com/very/long/url",
  "short_code": "aBc123"
}
```

### 2. Redirection

**GET** `/:code`

```bash
curl -L http://localhost:3000/aBc123
```

Automatically redirects to the original URL.

### 3. Statistics

**GET** `/api/v1/stats/:code`

```bash
curl http://localhost:3000/api/v1/stats/aBc123
```

**Response:**
```json
{
  "short_code": "aBc123",
  "original_url": "https://www.example.com/very/long/url",
  "created_at": "2024-01-15T10:30:00Z",
  "clicks": 42
}
```

### 4. Delete URL (Soft Delete)

**DELETE** `/api/v1/delete/:code`

**Authentication:** Required (API Key)

```bash
curl -X DELETE http://localhost:3000/api/v1/delete/aBc123 \
  -H "Authorization: Bearer your-api-key-here"
```

**Response:**
```json
{
  "message": "URL deleted successfully",
  "short_code": "aBc123"
}
```

### 5. Health Check

**GET** `/health`

```bash
curl http://localhost:3000/health
```

**Response:**
```json
{
  "status": "ok",
  "service": "TinyURL"
}
```

## Make Commands

```bash
make help          # Show help
make dev           # Local development
make build         # Build application
make docker-up     # Start Docker services
make docker-down   # Stop Docker services
make test          # Run tests
make clean         # Clean generated files
make logs          # View service logs
```

## Architecture

### Shortening Flow
1. Client sends long URL via POST
2. URL is validated
3. Unique short code is generated (6 characters)
4. Saved to PostgreSQL
5. Cached in Redis (24h TTL)
6. Short URL is returned

### Redirection Flow
1. Client accesses short URL
2. Search in Redis cache
3. If not in cache, search in PostgreSQL
4. Update cache for future accesses
5. Increment click counter (async)
6. Redirect to original URL

## Database

### PostgreSQL Schema

```sql
CREATE TABLE urls (
    id SERIAL PRIMARY KEY,
    short_code VARCHAR(6) NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    clicks INTEGER DEFAULT 0,
    deleted_at TIMESTAMP NULL
);
```

**Soft Delete**: URLs are not physically deleted, but marked with `deleted_at` timestamp. Deleted URLs are automatically filtered out from all queries.

### Redis Cache

- **Key:** `short_code`
- **Value:** JSON of URL object
- **TTL:** Configurable via `CACHE_TTL` environment variable (default: 24h)

## Docker Configuration

### Services

- **PostgreSQL:** Port 5433
- **Redis:** Port 6380  
- **App:** Port 3000

### Persistent Volumes

- `postgres_data`: PostgreSQL data
- `redis_data`: Redis data

## Development

### Adding New Features

1. Define model in `internal/models/`
2. Implement repository interface in `internal/repository/`
3. Add business logic in `internal/service/`
4. Create handler in `internal/handlers/`
5. Add route in `cmd/server/main.go`

### Architecture

The application follows a clean architecture with these layers:

- **Handlers**: HTTP request/response handling
- **Services**: Business logic and orchestration
- **Repositories**: Data access abstraction
- **Database**: Data persistence implementation

### Testing

```bash
make test
```

## Monitoring

### Logs

```bash
# View logs of all services
make logs

# View specific logs
docker compose logs -f app
docker compose logs -f postgres
docker compose logs -f redis
```

### Metrics

- `/health` endpoint for health checks
- Click statistics per URL
- Structured logs with Fiber logger

## License

MIT License