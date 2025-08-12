# Harbor Runtime Behavior Profile Scanner Makefile

# Variables
BINARY_NAME=harbor-runtime-scanner
BINARY_UNIX=$(BINARY_NAME)_unix
DOCKER_IMAGE=harbor-runtime-scanner
DOCKER_TAG=latest
GO_FILES=$(shell find . -name "*.go" -type f)
CONFIG_FILE=config.yaml

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_DIR=bin

# Build flags
LDFLAGS=-ldflags "-X main.Version=$(shell git describe --tags --always --dirty) -X main.BuildTime=$(shell date -u '+%Y-%m-%d_%H:%M:%S')"

.PHONY: all build clean test coverage deps lint docker-build docker-run deploy undeploy help

# Default target
all: clean deps test build

# Build the application
build: clean
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BINARY_DIR)
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME) ./cmd/scanner-adapter
	@echo "Build complete: $(BINARY_DIR)/$(BINARY_NAME)"

# Build for multiple platforms
build-all: clean deps
	@echo "Building for multiple platforms..."
	@mkdir -p $(BINARY_DIR)
	
	# Linux
	GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/scanner-adapter
	
	# Windows
	GOOS=windows GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/scanner-adapter
	
	# macOS
	GOOS=darwin GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BINARY_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/scanner-adapter
	
	@echo "Multi-platform build complete"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf $(BINARY_DIR)
	@go clean -testcache

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run unit tests only
test-unit:
	@echo "Running unit tests..."
	$(GOTEST) -v ./internal/...

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	$(GOTEST) -v -tags=integration ./tests/...

# Run end-to-end tests
test-e2e:
	@echo "Running end-to-end tests..."
	$(GOTEST) -v -tags=e2e ./tests/e2e/...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Update dependencies
deps-update:
	@echo "Updating dependencies..."
	$(GOMOD) get -u ./...
	$(GOMOD) tidy

# Run linters
lint:
	@echo "Running linters..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not found, installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run; \
	fi

# Format code
fmt:
	@echo "Formatting code..."
	@if command -v goimports >/dev/null 2>&1; then \
		find . -name "*.go" -not -path "./vendor/*" -exec goimports -w {} \;; \
	else \
		echo "goimports not found, installing..."; \
		go install golang.org/x/tools/cmd/goimports@latest; \
		find . -name "*.go" -not -path "./vendor/*" -exec goimports -w {} \;; \
	fi
	$(GOCMD) fmt ./...

# Generate mock files
generate:
	@echo "Generating mock files..."
	@if command -v mockgen >/dev/null 2>&1; then \
		mockgen -source=internal/storage/interface.go -destination=internal/storage/mocks.go -package=storage; \
		mockgen -source=internal/kubescape/client.go -destination=internal/kubescape/mocks.go -package=kubescape; \
	else \
		echo "mockgen not found, installing..."; \
		go install github.com/golang/mock/mockgen@latest; \
		mockgen -source=internal/storage/interface.go -destination=internal/storage/mocks.go -package=storage; \
		mockgen -source=internal/kubescape/client.go -destination=internal/kubescape/mocks.go -package=kubescape; \
	fi

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .
	@echo "Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)"

# Run Docker container
docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE):$(DOCKER_TAG)

# Deploy to Kubernetes
deploy:
	@echo "Deploying to Kubernetes..."
	kubectl apply -f deployments/namespace.yaml
	kubectl apply -f deployments/configmap.yaml
	kubectl apply -f deployments/secret.yaml
	kubectl apply -f deployments/deployment.yaml
	kubectl apply -f deployments/service.yaml
	kubectl apply -f deployments/ingress.yaml
	@echo "Deployment complete"

# Undeploy from Kubernetes
undeploy:
	@echo "Undeploying from Kubernetes..."
	kubectl delete -f deployments/ingress.yaml --ignore-not-found=true
	kubectl delete -f deployments/service.yaml --ignore-not-found=true
	kubectl delete -f deployments/deployment.yaml --ignore-not-found=true
	kubectl delete -f deployments/secret.yaml --ignore-not-found=true
	kubectl delete -f deployments/configmap.yaml --ignore-not-found=true
	kubectl delete -f deployments/namespace.yaml --ignore-not-found=true
	@echo "Undeployment complete"

# Upgrade existing deployment
upgrade:
	@echo "Upgrading deployment..."
	kubectl rollout restart deployment/$(BINARY_NAME) -n harbor-runtime-scanner
	kubectl rollout status deployment/$(BINARY_NAME) -n harbor-runtime-scanner
	@echo "Upgrade complete"

# Show deployment status
status:
	@echo "Deployment status:"
	kubectl get pods -n harbor-runtime-scanner
	kubectl get services -n harbor-runtime-scanner
	kubectl get ingress -n harbor-runtime-scanner

# Configure Harbor integration
configure-harbor:
	@echo "Configuring Harbor integration..."
	@echo "Please follow the Harbor configuration guide in docs/harbor-integration.md"

# Run the application locally
run:
	@echo "Running application locally..."
	$(GOBUILD) -o $(BINARY_DIR)/$(BINARY_NAME) ./cmd/scanner-adapter
	$(BINARY_DIR)/$(BINARY_NAME) -c $(CONFIG_FILE)

# Run with hot reload (requires air)
dev:
	@echo "Running with hot reload..."
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "air not found, installing..."; \
		go install github.com/cosmtrek/air@latest; \
		air; \
	fi

# Create sample configuration
config:
	@echo "Creating sample configuration..."
	@if [ ! -f $(CONFIG_FILE) ]; then \
		cp config/config.yaml.sample $(CONFIG_FILE); \
		echo "Configuration file created: $(CONFIG_FILE)"; \
		echo "Please update the configuration with your settings."; \
	else \
		echo "Configuration file already exists: $(CONFIG_FILE)"; \
	fi

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golang/mock/mockgen@latest
	go install github.com/cosmtrek/air@latest
	@echo "Development tools installed"

# Security scan
security-scan:
	@echo "Running security scan..."
	@if command -v gosec >/dev/null 2>&1; then \
		gosec ./...; \
	else \
		echo "gosec not found, installing..."; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
		gosec ./...; \
	fi

# Performance benchmark
benchmark:
	@echo "Running benchmarks..."
	$(GOTEST) -bench=. -benchmem ./...

# Show help
help:
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  build-all      - Build for multiple platforms"
	@echo "  clean          - Clean build artifacts"
	@echo "  test           - Run all tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  test-unit      - Run unit tests only"
	@echo "  test-integration - Run integration tests"
	@echo "  test-e2e       - Run end-to-end tests"
	@echo "  deps           - Install dependencies"
	@echo "  deps-update    - Update dependencies"
	@echo "  lint           - Run linters"
	@echo "  fmt            - Format code"
	@echo "  generate       - Generate mock files"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  deploy         - Deploy to Kubernetes"
	@echo "  undeploy       - Remove from Kubernetes"
	@echo "  upgrade        - Upgrade existing deployment"
	@echo "  status         - Show deployment status"
	@echo "  configure-harbor - Configure Harbor integration"
	@echo "  run            - Run locally"
	@echo "  dev            - Run with hot reload"
	@echo "  config         - Create sample configuration"
	@echo "  install-tools  - Install development tools"
	@echo "  security-scan  - Run security scan"
	@echo "  benchmark      - Run performance benchmarks"
	@echo "  help           - Show this help message" 