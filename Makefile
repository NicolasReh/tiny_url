.PHONY: help dev build docker-up docker-down test clean

help: ## Mostrar ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

dev: ## Iniciar desarrollo local
	go mod tidy
	docker-compose up -d postgres redis
	sleep 5
	go run main.go

build: ## Compilar la aplicación
	go mod tidy
	go build -o bin/tiny_url main.go

docker-up: ## Levantar todos los servicios con Docker
	docker-compose up -d

docker-down: ## Detener todos los servicios Docker
	docker-compose down

docker-build: ## Construir la imagen Docker
	docker build -t tiny_url .

test: ## Ejecutar tests
	go test -v ./...

clean: ## Limpiar archivos generados
	rm -rf bin/
	docker-compose down -v

logs: ## Ver logs de los servicios
	docker-compose logs -f

install: ## Instalar dependencias
	go mod tidy
	go mod download 