.PHONY: build run test clean docker-build docker-run deps

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build parameters
BINARY_NAME=telegram-expense-bot
BINARY_PATH=./$(BINARY_NAME)
CMD_PATH=./cmd

# Default target
all: deps test build

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Build the application
build:
	$(GOBUILD) -o $(BINARY_PATH) $(CMD_PATH)

# Build with race detection
build-race:
	$(GOBUILD) -race -o $(BINARY_PATH) $(CMD_PATH)

# Run the application
run:
	$(GOBUILD) -o $(BINARY_PATH) $(CMD_PATH)
	$(BINARY_PATH)

# Run with race detection
run-race:
	$(GOBUILD) -race -o $(BINARY_PATH) $(CMD_PATH)
	$(BINARY_PATH)

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with race detection
test-race:
	$(GOTEST) -race -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_PATH)
	rm -f coverage.out coverage.html

# Format code
fmt:
	$(GOCMD) fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Build Docker image
docker-build:
	docker build -t expense-tracker-bot .

# Run Docker container
docker-run:
	docker-compose up -d

# Stop Docker container
docker-stop:
	docker-compose down

# View Docker logs
docker-logs:
	docker-compose logs -f

# Development setup
dev-setup:
	cp .env.example .env
	@echo "Please edit .env file with your configuration"

# Database reset (removes SQLite database)
db-reset:
	rm -f ./data/expenses.db
	@echo "Database reset. It will be recreated on next run."

# Generate documentation
docs:
	@echo "Generating documentation..."
	$(GOCMD) doc -all ./... > docs/api.md

# Help target
help:
	@echo "Available targets:"
	@echo "  deps          - Install dependencies"
	@echo "  build         - Build the application"
	@echo "  run           - Build and run the application"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  clean         - Clean build artifacts"
	@echo "  fmt           - Format code"
	@echo "  lint          - Lint code (requires golangci-lint)"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run with Docker Compose"
	@echo "  docker-stop   - Stop Docker containers"
	@echo "  docker-logs   - View Docker logs"
	@echo "  dev-setup     - Setup development environment"
	@echo "  db-reset      - Reset database"
	@echo "  help          - Show this help message"
