.PHONY: help dev build docker-up docker-down test clean

help: ## Show help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

dev: ## Start local development
	go mod tidy
	docker compose up -d postgres redis
	sleep 5
	go run ./cmd/server

build: ## Build application
	go mod tidy
	go build -o bin/tiny_url ./cmd/server

docker-up: ## Start all Docker services
	docker compose up -d

docker-down: ## Stop all Docker services
	docker compose down

docker-build: ## Build Docker image
	docker build -t tiny_url .

test: ## Run tests
	go test -v ./...

clean: ## Clean generated files
	rm -rf bin/
	docker compose down -v

logs: ## View service logs
	docker compose logs -f

prometheus: ## Open Prometheus UI
	@echo "Opening Prometheus UI at http://localhost:9090"
	@xdg-open http://localhost:9090 2>/dev/null || open http://localhost:9090 2>/dev/null || echo "Please open http://localhost:9090 in your browser"

grafana: ## Open Grafana UI
	@echo "Opening Grafana UI at http://localhost:3001"
	@xdg-open http://localhost:3001 2>/dev/null || open http://localhost:3001 2>/dev/null || echo "Please open http://localhost:3001 in your browser"

grafana-logs: ## View Grafana logs
	docker compose logs -f grafana

grafana-status: ## Check Grafana status
	@echo "Checking Grafana status..."
	@curl -s http://localhost:3001/api/health || echo "Grafana not responding"
	@echo "Checking dashboards..."
	@curl -s -u admin:admin http://localhost:3001/api/search 2>/dev/null | jq '.' || echo "Cannot access dashboards API"

metrics: ## View application metrics
	curl -s http://localhost:3000/metrics

install: ## Install dependencies
	go mod tidy
	go mod download 