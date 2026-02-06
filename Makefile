.PHONY: run build test lint clean migrate-up migrate-down help

# Variables
APP_NAME=go-reservation
BUILD_DIR=bin
CMD_DIR=cmd/api
MIGRATION_DIR=migrations

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GORUN=$(GOCMD) run
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt

# Database
DATABASE_URL=postgres://postgres:your_password@localhost:5432/go_reservation?sslmode=disable

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

run: ## Run the application
	@echo "Starting $(APP_NAME)..."
	$(GORUN) $(CMD_DIR)/main.go

build: ## Build the application binary
	@echo "Building $(APP_NAME)..."
	mkdir -p $(BUILD_DIR)
	$(GOBUILD) -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)/main.go
	@echo "Binary created: $(BUILD_DIR)/$(APP_NAME)"

test: ## Run all tests
	@echo "Running tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-domain: ## Run domain layer tests
	@echo "Running domain tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./domain/...

test-application: ## Run application layer tests
	@echo "Running application tests..."
	$(GOTEST) -v -race -coverprofile=coverage.out ./application/...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	$(GOTEST) -v -tags=integration -race -coverprofile=coverage.out ./tests/integration/...

lint: ## Run golangci-lint
	@echo "Running linters..."
	golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	$(GOFMT) -s -w .

vet: ## Run go vet
	@echo "Running go vet..."
	$(GOCMD) vet ./...

migrate-up: ## Run database migrations
	@echo "Running migrations UP..."
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" up

migrate-down: ## Rollback database migrations
	@echo "Running migrations DOWN..."
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" down 1

migrate-version: ## Show current migration version
	@echo "Current migration version:"
	migrate -path $(MIGRATION_DIR) -database "$(DATABASE_URL)" version

migrate-create: ## Create new migration (usage: make migrate-create NAME=create_users)
	@echo "Creating new migration: $(NAME)"
	migrate create -ext sql -dir $(MIGRATION_DIR) $(NAME)

clean: ## Clean build artifacts
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	rm -f *.log

deps: ## Download dependencies
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

mocks: ## Generate mocks using Mockery
	@echo "Generating mocks..."
	mockery --all --output=./mocks --dir=./domain/repository

docker-build: ## Build Docker image
	@echo "Building Docker image..."
	docker build -t $(APP_NAME):latest .

docker-run: ## Run with Docker Compose
	@echo "Running with Docker Compose..."
	docker-compose up -d

.DEFAULT_GOAL := help
