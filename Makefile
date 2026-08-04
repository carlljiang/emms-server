.PHONY: all build run clean test docker-build docker-up docker-down

APP_NAME := emms-server
BUILD_DIR := bin

all: build

# Build
build:
	@echo "Building $(APP_NAME)..."
	@go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

# Run locally
run:
	@echo "Starting $(APP_NAME)..."
	@go run ./cmd/server

# Run with dev dependencies
dev:
	@docker-compose up -d mysql redis
	@sleep 5
	@go run ./cmd/server

# Test
test:
	@go test -v -race -cover ./...

# Test coverage
test-cover:
	@go test -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# Lint
lint:
	@golangci-lint run ./...

# Clean
clean:
	@rm -rf $(BUILD_DIR)
	@go clean

# Docker
docker-build:
	@docker build -t $(APP_NAME):latest .

docker-up:
	@docker-compose up -d

docker-down:
	@docker-compose down

docker-restart:
	@docker-compose down && docker-compose up -d --build

# Dependencies
deps:
	@go mod tidy
	@go mod download

# Swagger (requires swaggo)
swagger:
	@swag init -g cmd/server/main.go -o docs/swagger

# Migrations
migrate-up:
	@echo "Auto-migration runs on server startup"

# Help
help:
	@echo "Available targets:"
	@echo "  build         Build the application"
	@echo "  run           Run the application locally"
	@echo "  dev           Start MySQL & Redis in Docker, then run the app"
	@echo "  test          Run tests"
	@echo "  test-cover    Run tests with coverage report"
	@echo "  lint          Run linter"
	@echo "  clean         Clean build artifacts"
	@echo "  docker-build  Build Docker image"
	@echo "  docker-up     Start all services with docker-compose"
	@echo "  docker-down   Stop all docker-compose services"
	@echo "  deps          Install Go dependencies"
