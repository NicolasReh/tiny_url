.PHONY: help dev build docker-up docker-down test clean logs install loki-clear

help: ## Show help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

dev: ## Start local development
	go mod tidy
	docker compose up -d postgres redis
	sleep 5
	go run ./cmd/server

build: ## Build application
	go mod tidy
	go build -o bin/tiny_url.o ./cmd/server

docker-up: ## Start all Docker services
	docker compose up -d

docker-down: ## Stop all Docker services
	docker compose down

docker-build: ## Build Docker image
	docker build -t tiny_url-app .

test: ## Run tests
	go test -v ./...

clean: ## Clean generated files
	rm -rf bin/
	docker compose down -v

logs: ## View service logs
	docker compose logs -f

install: ## Install dependencies
	go mod tidy
	go mod download 

loki-clear: ## Borrar todos los logs almacenados por Loki (limpia volumen y reinicia Loki)
	@echo "Deteniendo Loki..."
	docker compose stop loki
	@echo "Eliminando datos del volumen de Loki..."
	docker run --rm -v tiny_url_loki_data:/loki alpine sh -c "rm -rf /loki/*"
	@echo "Iniciando Loki nuevamente..."
	docker compose start loki
	@echo "✅ Logs de Loki borrados."