.PHONY: help build run test clean docker-build docker-up docker-down lint fmt vet

# Variables
APP_NAME=traffic-api
DOCKER_IMAGE=traffic-flow-predictor
GO_FILES=$(shell find . -name '*.go' -not -path "./vendor/*")

help: ## Display this help screen
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@go build -o $(APP_NAME) ./cmd/main.go
	@echo "Build complete!"

run: ## Run the application locally
	@echo "Running $(APP_NAME)..."
	@go run ./cmd/main.go

test: ## Run tests
	@echo "Running tests..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	@echo "Tests complete!"

test-coverage: test ## Run tests with coverage report
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	@echo "Cleaning..."
	@rm -f $(APP_NAME)
	@rm -f coverage.txt coverage.html
	@echo "Clean complete!"

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE) .
	@echo "Docker image built!"

docker-up: ## Start all services with Docker Compose
	@echo "Starting services..."
	@docker-compose up -d
	@echo "Services started!"

docker-down: ## Stop all services
	@echo "Stopping services..."
	@docker-compose down
	@echo "Services stopped!"

docker-logs: ## View logs from all services
	@docker-compose logs -f

docker-restart: docker-down docker-up ## Restart all services

lint: ## Run linter
	@echo "Running linter..."
	@golangci-lint run ./...
	@echo "Linting complete!"

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "Formatting complete!"

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...
	@echo "Vet complete!"

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "Dependencies downloaded!"

install-tools: ## Install development tools
	@echo "Installing tools..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "Tools installed!"

migrate-up: ## Run database migrations
	@echo "Running migrations..."
	@docker-compose exec postgres psql -U user -d traffic_db -f /docker-entrypoint-initdb.d/init.sql
	@echo "Migrations complete!"

db-shell: ## Open PostgreSQL shell
	@docker-compose exec postgres psql -U user -d traffic_db

redis-cli: ## Open Redis CLI
	@docker-compose exec redis redis-cli

benchmark: ## Run benchmark tests
	@echo "Running benchmarks..."
	@ab -n 1000 -c 100 -p test_payload.json -T application/json http://localhost:8080/predict-traffic
	@echo "Benchmark complete!"

health-check: ## Check API health
	@curl -s http://localhost:8080/health | jq

all: clean deps fmt vet test build ## Run all checks and build

