# TinyURL Test Suite

Comprehensive test suite for the TinyURL service with 100% code coverage target.

## Test Structure

```
internal/test/
├── analytics/          # Analytics package tests (Kafka, InfluxDB)
├── apperrors/          # Custom error tests
├── config/             # Configuration management tests
├── database/           # Database layer tests (PostgreSQL, Redis)
├── handlers/           # HTTP handler tests
├── integration/        # End-to-end integration tests
├── middleware/         # Middleware tests (auth, analytics)
├── models/             # Data model tests
├── repository/         # Repository pattern tests
├── service/            # Business logic tests
├── utils/              # Utility function tests
├── coverage_test.go    # Coverage verification test
└── README.md          # This file
```

## Running Tests

### All Tests
```bash
go test -v ./internal/test/...
```

### Specific Package
```bash
go test -v ./internal/test/utils/...
go test -v ./internal/test/handlers/...
```

### With Coverage
```bash
go test -v -coverprofile=coverage.out ./internal/test/...
go tool cover -html=coverage.out -o coverage.html
```

### Coverage Report
```bash
go test -v -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## Test Features

### Unit Tests
- **Utils**: Short code generation, uniqueness validation
- **Models**: Data structure validation, JSON marshaling
- **Config**: Environment variable loading, validation
- **Database**: PostgreSQL/Redis operations with mocks
- **Repository**: Data access layer with mocked dependencies
- **Service**: Business logic with comprehensive error handling
- **Handlers**: HTTP request/response handling
- **Middleware**: Authentication and analytics tracking

### Integration Tests
- **Full Workflow**: Complete URL shortening and redirection flow
- **Cache Integration**: Redis cache hit/miss scenarios
- **Analytics Pipeline**: Event tracking through middleware
- **Error Scenarios**: 404s, authentication failures
- **Health Checks**: Service status verification

### Mocking Strategy
- **Database**: SQL mock for PostgreSQL, miniredis for Redis
- **Kafka**: Mock producer/consumer for analytics
- **InfluxDB**: Mock store for metrics
- **HTTP**: Fiber test framework for handlers

### Test Coverage Goals
- **Target**: 100% line coverage
- **Verification**: Automated coverage checking
- **Reporting**: HTML and text coverage reports

## Dependencies

### Testing Libraries
- `github.com/stretchr/testify` - Assertions and testing utilities
- `github.com/DATA-DOG/go-sqlmock` - SQL database mocking
- `github.com/alicebob/miniredis/v2` - Redis server mocking

### Test-Specific Dependencies
- `github.com/gofiber/fiber/v2` - HTTP testing framework
- Standard Go testing package

## Coverage Verification

The test suite includes automated coverage verification:
- Minimum coverage threshold: 95%
- Fails CI/CD if coverage drops below threshold
- Generates detailed coverage reports

## Running in CI/CD

```bash
# Install dependencies
go mod download

# Run tests with coverage
go test -v -race -coverprofile=coverage.out ./...

# Verify coverage threshold
go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//'

# Generate HTML report
go tool cover -html=coverage.out -o coverage.html
```

## Test Patterns

### Error Handling
Every function tests both success and failure paths:
```go
func TestFunction_Success(t *testing.T) { /* happy path */ }
func TestFunction_Error(t *testing.T) { /* error cases */ }
```

### Mock Usage
Comprehensive mocking for external dependencies:
```go
type mockDependency struct {
    funcToMock func(args) (return, error)
}
```

### Table-Driven Tests
Used for multiple input scenarios:
```go
tests := []struct {
    name     string
    input    interface{}
    expected interface{}
    hasError bool
}{
    // test cases
}
```

## Maintenance

### Adding New Tests
1. Create test file in appropriate package directory
2. Follow naming convention: `*_test.go`
3. Include both positive and negative test cases
4. Add mocks for external dependencies
5. Verify coverage impact

### Updating Tests
1. Keep tests synchronized with code changes
2. Update mocks when interfaces change
3. Maintain coverage threshold
4. Review integration test scenarios

## Performance Testing

Benchmarks included for critical paths:
```bash
go test -bench=. -benchmem ./internal/test/...
```

Focus areas:
- Short code generation performance
- Cache operations
- Database queries
- JSON marshaling/unmarshaling
