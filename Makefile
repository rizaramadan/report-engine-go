.PHONY: help build run test docker-up docker-down docker-logs docker-rebuild clean test-pdf

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the Go application
	@echo "Building application..."
	go build -o bin/server src/cmd/server/main.go

run: ## Run the application locally
	@echo "Running application..."
	go run src/cmd/server/main.go

test: ## Run tests
	@echo "Running tests..."
	go test -v ./...

docker-up: ## Start all Docker services
	@echo "Starting Docker services..."
	docker-compose up -d
	@echo "Waiting for services to be ready..."
	@sleep 10
	@echo "Services started! Check status with: make docker-status"

docker-down: ## Stop all Docker services
	@echo "Stopping Docker services..."
	docker-compose down

docker-down-clean: ## Stop Docker services and remove volumes
	@echo "Stopping Docker services and removing volumes..."
	docker-compose down -v

docker-logs: ## Show logs from all services
	docker-compose logs -f

docker-logs-app: ## Show logs from app service only
	docker-compose logs -f app

docker-status: ## Show status of all services
	@echo "Docker services status:"
	@docker-compose ps

docker-rebuild: ## Rebuild and restart the app service
	@echo "Rebuilding app service..."
	docker-compose up -d --build app
	@echo "App service rebuilt and restarted"

docker-restart: ## Restart all services
	@echo "Restarting all services..."
	docker-compose restart

test-pdf: ## Run PDF generation tests
	@echo "Running PDF generation tests..."
	@./test-pdf-generation.sh

clean: ## Clean up generated files
	@echo "Cleaning up..."
	rm -rf bin/
	rm -rf dist/
	rm -rf test-outputs/
	rm -rf localstack-data/
	@echo "Clean complete"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

fmt: ## Format code
	@echo "Formatting code..."
	go fmt ./...

vet: ## Run go vet
	@echo "Running go vet..."
	go vet ./...

lint: fmt vet ## Run linters

dev-setup: ## Setup development environment with Docker
	@echo "Setting up development environment..."
	@make docker-up
	@echo ""
	@echo "Development environment ready!"
	@echo "- API: http://localhost:8080"
	@echo "- Jaeger UI: http://localhost:16686"
	@echo "- LocalStack S3: http://localhost:4566"
	@echo ""
	@echo "Run 'make test-pdf' to test PDF generation"

dev-teardown: ## Teardown development environment
	@echo "Tearing down development environment..."
	@make docker-down-clean
	@make clean

# Quick shortcuts
up: docker-up ## Alias for docker-up
down: docker-down ## Alias for docker-down
logs: docker-logs ## Alias for docker-logs
status: docker-status ## Alias for docker-status
rebuild: docker-rebuild ## Alias for docker-rebuild

