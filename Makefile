# Makefile for golang-ecomm

# Variables
APP_NAME := golang-ecomm
GO_VERSION := 1.23
DOCKER_IMAGE := $(APP_NAME):latest
DOCKER_REGISTRY := ghcr.io/yourusername

# Build flags
BUILD_DIR := ./bin
BUILD_FLAGS := -a -installsuffix cgo
LDFLAGS := -w -s

.PHONY: help build test run clean docker docker-run lint fmt vet security deps tidy

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps: ## Install dependencies
	go mod download
	go mod verify

tidy: ## Tidy dependencies
	go mod tidy

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint
	golangci-lint run

security: ## Run gosec security scan
	gosec ./...

test: ## Run tests
	go test -race -coverprofile=coverage.out ./...

test-verbose: ## Run tests with verbose output
	go test -v -race -coverprofile=coverage.out ./...

test-coverage: test ## Show test coverage
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out

build: ## Build the application
	mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 GOOS=linux go build $(BUILD_FLAGS) -ldflags "$(LDFLAGS)" -o $(BUILD_DIR)/$(APP_NAME) ./cmd/server

run: ## Run the application
	go run ./cmd/server

docker: ## Build Docker image
	docker build -t $(DOCKER_IMAGE) .

docker-run: ## Run Docker container
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

docker-compose-up: ## Start services with docker-compose
	docker-compose up -d

docker-compose-down: ## Stop services with docker-compose
	docker-compose down

docker-compose-logs: ## Show docker-compose logs
	docker-compose logs -f

clean: ## Clean build artifacts
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

# Development helpers
dev-setup: deps ## Set up development environment
	cp .env.example .env
	@echo "Development environment set up!"
	@echo "1. Edit .env with your configuration"
	@echo "2. Run 'make docker-compose-up' to start dependencies"
	@echo "3. Run 'make run' to start the application"

ci: fmt vet lint test ## Run all CI checks

check: ci ## Alias for ci

# Production helpers
release: clean build docker ## Build release artifacts

deploy-staging: ## Deploy to staging (placeholder)
	@echo "Deploying to staging..."
	# Add staging deployment logic here

deploy-production: ## Deploy to production (placeholder)
	@echo "Deploying to production..."
	# Add production deployment logic here

# Kubernetes helpers
k8s-deploy: ## Deploy to Kubernetes
	kubectl apply -f deployments/k8s/

k8s-delete: ## Delete from Kubernetes
	kubectl delete -f deployments/k8s/

k8s-logs: ## Show Kubernetes logs
	kubectl logs -f -l app=ecomm-app -n ecomm

# Database helpers
db-migrate: ## Run database migrations
	@echo "Running database migrations..."
	# Add migration logic here

db-seed: ## Seed database with sample data
	@echo "Seeding database..."
	# Add seeding logic here

# Monitoring helpers
metrics: ## Show application metrics
	curl -s http://localhost:8080/metrics

health: ## Check application health
	curl -s http://localhost:8080/health | jq

# Tools
install-tools: ## Install development tools
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/github-action-gosec@latest