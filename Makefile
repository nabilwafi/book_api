# Go Circuit Breaker Application Makefile
# This Makefile provides convenient commands for development, testing, and deployment

# Variables
APP_NAME := go_book_api
MAIN_PATH := cmd/main.go
BUILD_DIR := build
COVERAGE_DIR := coverage
DOCKER_IMAGE := $(APP_NAME):latest
GO_VERSION := 1.21

# Default environment
ENV ?= development

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[1;33m
BLUE := \033[0;34m
MAGENTA := \033[0;35m
CYAN := \033[0;36m
WHITE := \033[1;37m
NC := \033[0m

# Help target
.PHONY: help
help: ## Show this help message
	@echo "$(MAGENTA)Go Circuit Breaker Application$(NC)"
	@echo "$(MAGENTA)==============================$(NC)"
	@echo ""
	@echo "$(CYAN)Available targets:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "$(CYAN)Environment Management:$(NC)"
	@echo "  $(YELLOW)make env ENV=dev$(NC)        Setup development environment"
	@echo "  $(YELLOW)make env ENV=prod$(NC)       Setup production environment"
	@echo "  $(YELLOW)make env ENV=test$(NC)       Setup testing environment"

# Environment setup
.PHONY: env
env: ## Setup environment (ENV=dev|prod|test)
	@echo "$(BLUE)Setting up $(ENV) environment...$(NC)"
	@if [ "$(OS)" = "Windows_NT" ]; then \
		powershell -ExecutionPolicy Bypass -File scripts/env-setup.ps1 -Environment $(ENV); \
	else \
		chmod +x scripts/env-setup.sh && ./scripts/env-setup.sh $(ENV); \
	fi

# Development targets
.PHONY: dev
dev: env-dev deps ## Setup development environment and start the application
	@echo "$(GREEN)Starting development server...$(NC)"
	@go run $(MAIN_PATH)

.PHONY: env-dev
env-dev: ## Setup development environment
	@$(MAKE) env ENV=development

.PHONY: env-prod
env-prod: ## Setup production environment
	@$(MAKE) env ENV=production

.PHONY: env-test
env-test: ## Setup testing environment
	@$(MAKE) env ENV=testing

# Dependencies
.PHONY: deps
deps: ## Download and install dependencies
	@echo "$(BLUE)Installing dependencies...$(NC)"
	@go mod download
	@go mod tidy

.PHONY: deps-update
deps-update: ## Update all dependencies
	@echo "$(BLUE)Updating dependencies...$(NC)"
	@go get -u ./...
	@go mod tidy

# Build targets
.PHONY: build
build: ## Build the application
	@echo "$(BLUE)Building application...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "$(GREEN)Build completed: $(BUILD_DIR)/$(APP_NAME)$(NC)"

.PHONY: build-prod
build-prod: ## Build for production with optimizations
	@echo "$(BLUE)Building for production...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags '-extldflags "-static"' -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)
	@echo "$(GREEN)Production build completed: $(BUILD_DIR)/$(APP_NAME)$(NC)"

.PHONY: build-windows
build-windows: ## Build for Windows
	@echo "$(BLUE)Building for Windows...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME).exe $(MAIN_PATH)
	@echo "$(GREEN)Windows build completed: $(BUILD_DIR)/$(APP_NAME).exe$(NC)"

.PHONY: build-mac
build-mac: ## Build for macOS
	@echo "$(BLUE)Building for macOS...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(APP_NAME)-mac $(MAIN_PATH)
	@echo "$(GREEN)macOS build completed: $(BUILD_DIR)/$(APP_NAME)-mac$(NC)"

# Testing targets
.PHONY: test
test: env-test ## Run all tests
	@echo "$(BLUE)Running tests...$(NC)"
	@go test ./... -v

.PHONY: test-short
test-short: ## Run tests with short flag
	@echo "$(BLUE)Running short tests...$(NC)"
	@go test ./... -short

.PHONY: test-race
test-race: ## Run tests with race detection
	@echo "$(BLUE)Running tests with race detection...$(NC)"
	@go test ./... -race

.PHONY: test-coverage
test-coverage: ## Run tests with coverage report
	@echo "$(BLUE)Running tests with coverage...$(NC)"
	@mkdir -p $(COVERAGE_DIR)
	@go test ./... -coverprofile=$(COVERAGE_DIR)/coverage.out
	@go tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html
	@echo "$(GREEN)Coverage report generated: $(COVERAGE_DIR)/coverage.html$(NC)"

.PHONY: test-benchmark
test-benchmark: ## Run benchmark tests
	@echo "$(BLUE)Running benchmark tests...$(NC)"
	@go test ./... -bench=. -benchmem

# Code quality targets
.PHONY: lint
lint: ## Run linter
	@echo "$(BLUE)Running linter...$(NC)"
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "$(YELLOW)golangci-lint not installed. Installing...$(NC)"; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

.PHONY: fmt
fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(NC)"
	@go fmt ./...

.PHONY: vet
vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(NC)"
	@go vet ./...

.PHONY: check
check: fmt vet lint ## Run all code quality checks
	@echo "$(GREEN)All checks completed$(NC)"

# Docker targets
.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(NC)"
	@docker build -t $(DOCKER_IMAGE) .
	@echo "$(GREEN)Docker image built: $(DOCKER_IMAGE)$(NC)"

.PHONY: docker-run
docker-run: ## Run application in Docker container
	@echo "$(BLUE)Running Docker container...$(NC)"
	@docker run --rm -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

.PHONY: docker-compose-up
docker-compose-up: ## Start all services with docker-compose
	@echo "$(BLUE)Starting services with docker-compose...$(NC)"
	@docker-compose up -d
	@echo "$(GREEN)Services started$(NC)"

.PHONY: docker-compose-down
docker-compose-down: ## Stop all services with docker-compose
	@echo "$(BLUE)Stopping services with docker-compose...$(NC)"
	@docker-compose down
	@echo "$(GREEN)Services stopped$(NC)"

.PHONY: docker-compose-logs
docker-compose-logs: ## Show docker-compose logs
	@docker-compose logs -f

# Database targets
.PHONY: db-migrate
db-migrate: ## Run database migrations
	@echo "$(BLUE)Running database migrations...$(NC)"
	@go run $(MAIN_PATH) migrate

.PHONY: db-seed
db-seed: ## Seed database with test data
	@echo "$(BLUE)Seeding database...$(NC)"
	@go run $(MAIN_PATH) seed

.PHONY: db-reset
db-reset: ## Reset database (drop and recreate)
	@echo "$(YELLOW)Resetting database...$(NC)"
	@go run $(MAIN_PATH) reset

# Cleanup targets
.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@echo "$(GREEN)Cleanup completed$(NC)"

.PHONY: clean-test
clean-test: ## Clean test containers and data
	@echo "$(BLUE)Cleaning test containers...$(NC)"
	@if [ "$(OS)" = "Windows_NT" ]; then \
		powershell -ExecutionPolicy Bypass -File scripts/env-setup.ps1 -Environment test; \
	else \
		chmod +x scripts/env-setup.sh && ./scripts/env-setup.sh test --cleanup; \
	fi

.PHONY: clean-docker
clean-docker: ## Clean Docker images and containers
	@echo "$(BLUE)Cleaning Docker artifacts...$(NC)"
	@docker system prune -f
	@echo "$(GREEN)Docker cleanup completed$(NC)"

# Monitoring targets
.PHONY: metrics
metrics: ## Start Prometheus and Grafana
	@echo "$(BLUE)Starting monitoring stack...$(NC)"
	@docker-compose -f docker-compose.yml up -d prometheus grafana
	@echo "$(GREEN)Monitoring stack started$(NC)"
	@echo "$(CYAN)Prometheus: http://localhost:9090$(NC)"
	@echo "$(CYAN)Grafana: http://localhost:3000 (admin/admin)$(NC)"

.PHONY: logs
logs: ## Start ELK stack for logging
	@echo "$(BLUE)Starting logging stack...$(NC)"
	@docker-compose -f docker-compose.yml up -d elasticsearch kibana logstash
	@echo "$(GREEN)Logging stack started$(NC)"
	@echo "$(CYAN)Kibana: http://localhost:5601$(NC)"

# Security targets
.PHONY: security-scan
security-scan: ## Run security scan
	@echo "$(BLUE)Running security scan...$(NC)"
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "$(YELLOW)gosec not installed. Installing...$(NC)"; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi

# Performance targets
.PHONY: profile-cpu
profile-cpu: ## Run CPU profiling
	@echo "$(BLUE)Running CPU profiling...$(NC)"
	@go test ./... -cpuprofile=cpu.prof -bench=.
	@go tool pprof cpu.prof

.PHONY: profile-mem
profile-mem: ## Run memory profiling
	@echo "$(BLUE)Running memory profiling...$(NC)"
	@go test ./... -memprofile=mem.prof -bench=.
	@go tool pprof mem.prof

# Release targets
.PHONY: release
release: check test build-prod ## Prepare release (run checks, tests, and build)
	@echo "$(GREEN)Release preparation completed$(NC)"

# Default target
.DEFAULT_GOAL := help