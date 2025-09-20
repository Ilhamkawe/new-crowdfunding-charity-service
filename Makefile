.PHONY: run build test clean docker-build docker-run

# Variables
APP_NAME=crowdfunding-api
BUILD_DIR=build
DOCKER_IMAGE=crowdfunding-api

# Default target
all: build

# Run the application
run:
	go run cmd/api/main.go

# Run seeder
seed:
	go run cmd/seeder/main.go

# Run migration
migrate:
	go run cmd/migrate/main.go

# Build the application
build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) cmd/api/main.go

# Test the application
test:
	go test -v ./...

# Test with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Download dependencies
deps:
	go mod download
	go mod tidy

# Database migration (if you want to add custom migrations later)
migrate-up:
	# Add your migration commands here

migrate-down:
	# Add your migration rollback commands here

# Docker commands
docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

# Docker Compose commands
docker-compose-up:
	docker-compose up -d

docker-compose-down:
	docker-compose down

docker-compose-logs:
	docker-compose logs -f

docker-compose-build:
	docker-compose build

# Start only database (for local development)
docker-db:
	docker-compose up -d postgres

# Start with pgAdmin
docker-dev:
	docker-compose --profile tools up -d

# Development setup
dev-setup:
	cp env.example .env
	go mod download

# Help
help:
	@echo "Available commands:"
	@echo "  run               - Run the application"
	@echo "  seed              - Run database seeder"
	@echo "  migrate           - Run database migration"
	@echo "  build             - Build the application"
	@echo "  test              - Run tests"
	@echo "  test-coverage     - Run tests with coverage"
	@echo "  clean             - Clean build artifacts"
	@echo "  fmt               - Format code"
	@echo "  lint              - Lint code"
	@echo "  deps              - Download dependencies"
	@echo "  docker-build      - Build Docker image"
	@echo "  docker-run        - Run Docker container"
	@echo "  docker-compose-up - Start with Docker Compose"
	@echo "  docker-compose-down - Stop Docker Compose"
	@echo "  docker-db         - Start only database"
	@echo "  docker-dev        - Start with pgAdmin"
	@echo "  dev-setup         - Setup development environment"
	@echo "  help              - Show this help"
