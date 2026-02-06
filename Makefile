.PHONY: build run test clean docker-build docker-run dev migrate lint fmt

# Variables
APP_NAME=storage
BINARY_NAME=bin/$(APP_NAME)
DOCKER_IMAGE=$(APP_NAME)-service
VERSION?=latest

# Go commands
GO=go
GOTEST=$(GO) test
GOBUILD=$(GO) build
GOCLEAN=$(GO) clean
GOGET=$(GO) get

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/main.go

# Run the application
run: build
	@echo "Running $(APP_NAME)..."
	./$(BINARY_NAME)

# Run in development mode with hot reload
dev:
	@echo "Running $(APP_NAME) in development mode..."
	air -c .air.toml

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v -race -cover ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOGET) -v ./...
	$(GO) mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...
	goimports -w .

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run ./...

# Generate swagger docs
swagger:
	@echo "Generating Swagger documentation..."
	@swag init -g cmd/main.go -o docs --parseDependency --parseInternal

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(VERSION) .

docker-run:
	@echo "Running Docker container..."
	docker run -p 5004:5004 --env-file .env $(DOCKER_IMAGE):$(VERSION)

docker-push:
	@echo "Pushing Docker image..."
	docker push $(DOCKER_IMAGE):$(VERSION)

# Docker compose commands
up:
	@echo "Starting services..."
	docker-compose up -d

down:
	@echo "Stopping services..."
	docker-compose down

up-dev:
	@echo "Starting development services..."
	docker-compose -f docker-compose.dev.yml up -d

down-dev:
	@echo "Stopping development services..."
	docker-compose -f docker-compose.dev.yml down

logs:
	@echo "Showing logs..."
	docker-compose logs -f storage

# Database migrations
migrate-up:
	@echo "Running migrations..."
	migrate -path migrations -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable" up

migrate-down:
	@echo "Rolling back migrations..."
	migrate -path migrations -database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable" down 1

migrate-create:
	@echo "Creating migration: $(name)"
	migrate create -ext sql -dir migrations -seq $(name)

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  run            - Build and run the application"
	@echo "  dev            - Run in development mode with hot reload"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download dependencies"
	@echo "  fmt            - Format code"
	@echo "  lint           - Lint code"
	@echo "  swagger        - Generate Swagger documentation"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  up             - Start services with docker-compose"
	@echo "  down           - Stop services"
	@echo "  up-dev         - Start development services"
	@echo "  down-dev       - Stop development services"
	@echo "  logs           - Show logs"
	@echo "  migrate-up     - Run database migrations"
	@echo "  migrate-down   - Rollback last migration"
	@echo "  migrate-create - Create new migration (name=migration_name)"
