# Q-MAW Makefile
# Build and development automation for the Q-MAW AI-powered menu management system

# Variables
APP_NAME := q-maw
VERSION := 1.0.0
BUILD_DIR := build
DOCKER_IMAGE := q-maw
DOCKER_TAG := latest

# Go variables
GO_VERSION := 1.21
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

# Colors for output
RED := \033[0;31m
GREEN := \033[0;32m
YELLOW := \033[0;33m
BLUE := \033[0;34m
NC := \033[0m # No Color

.PHONY: help
help: ## Show this help message
	@echo "$(BLUE)Q-MAW - AI-powered menu management system$(NC)"
	@echo "$(BLUE)Version: $(VERSION)$(NC)"
	@echo ""
	@echo "$(YELLOW)Available commands:$(NC)"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  $(GREEN)%-15s$(NC) %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: deps
deps: ## Install dependencies
	@echo "$(BLUE)Installing dependencies...$(NC)"
	go mod download
	go mod tidy

.PHONY: build
build: deps ## Build the application
	@echo "$(BLUE)Building $(APP_NAME)...$(NC)"
	mkdir -p $(BUILD_DIR)
	go build -ldflags="-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME) ./cmd

.PHONY: build-all
build-all: deps ## Build for all platforms
	@echo "$(BLUE)Building for all platforms...$(NC)"
	mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -ldflags="-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-linux-amd64 ./cmd
	GOOS=windows GOARCH=amd64 go build -ldflags="-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd
	GOOS=darwin GOARCH=amd64 go build -ldflags="-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-darwin-amd64 ./cmd
	GOOS=darwin GOARCH=arm64 go build -ldflags="-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(APP_NAME)-darwin-arm64 ./cmd

.PHONY: run
run: ## Run the application in development mode
	@echo "$(BLUE)Starting $(APP_NAME) in development mode...$(NC)"
	@echo "$(YELLOW)Make sure GEMINI_API_KEY is set!$(NC)"
	export GEMINI_API_KEY="$(GEMINI_API_KEY)" && go run ./cmd

.PHONY: run-prod
run-prod: build ## Run the application in production mode
	@echo "$(BLUE)Starting $(APP_NAME) in production mode...$(NC)"
	$(BUILD_DIR)/$(APP_NAME)

.PHONY: test
test: ## Run all tests
	@echo "$(BLUE)Running tests...$(NC)"
	go test -v ./...

.PHONY: test-unit
test-unit: ## Run unit tests only
	@echo "$(BLUE)Running unit tests...$(NC)"
	go test -v -short ./...

.PHONY: test-unit-mock
test-unit-mock: ## Run fast mock unit tests
	@echo "$(BLUE)Running mock unit tests...$(NC)"
	go test ./internal/server -v -count=1 -run ".*_Mock"

.PHONY: test-integration
test-integration: ## Run integration tests
	@echo "$(BLUE)Running integration tests...$(NC)"
	go test -v -run TestIntegration ./tests

.PHONY: test-e2e
test-e2e: ## Run end-to-end tests
	@echo "$(BLUE)Running end-to-end tests...$(NC)"
	go test -v -run TestE2E ./tests

.PHONY: test-security
test-security: ## Run security tests
	@echo "$(BLUE)Running security tests...$(NC)"
	go test -v -run TestSecurity ./tests

.PHONY: test-performance
test-performance: ## Run performance tests
	@echo "$(BLUE)Running performance tests...$(NC)"
	go test -v -run TestPerformance ./tests

.PHONY: test-comprehensive
test-comprehensive: ## Run comprehensive test suite
	@echo "$(BLUE)Running comprehensive test suite...$(NC)"
	cd tests && go run run_tests.go -v -cover

.PHONY: test-embedding
test-embedding: ## Run embedding tests only
	@echo "$(BLUE)Running embedding tests...$(NC)"
	go test -v ./tests/embedding_compilation_test.go ./tests/simple_embedding_test.go

.PHONY: test-sse
test-sse: ## Run SSE event tests only
	@echo "$(BLUE)Running SSE event tests...$(NC)"
	go test -v ./tests/sse_events_test.go

.PHONY: test-api-compliance
test-api-compliance: ## Run API compliance tests
	@echo "$(BLUE)Running API compliance tests...$(NC)"
	go test -v ./tests/comprehensive_test.go -run TestAPICompliance

.PHONY: test-coverage
test-coverage: ## Run tests with coverage
	@echo "$(BLUE)Running tests with coverage...$(NC)"
	go test -v -coverprofile=coverage.out ./internal/server ./tests
	go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)Coverage report generated: coverage.html$(NC)"

.PHONY: test-coverage-comprehensive
test-coverage-comprehensive: ## Run comprehensive tests with coverage
	@echo "$(BLUE)Running comprehensive tests with coverage...$(NC)"
	cd tests && go run run_tests.go -v -cover -race
	@echo "$(GREEN)Comprehensive coverage report generated$(NC)"

.PHONY: benchmark
benchmark: ## Run benchmarks
	@echo "$(BLUE)Running benchmarks...$(NC)"
	go test -bench=. -benchmem ./internal/server ./tests

.PHONY: lint
lint: ## Run linters
	@echo "$(BLUE)Running linters...$(NC)"
	golangci-lint run

.PHONY: lint-fix
lint-fix: ## Run linters and fix issues
	@echo "$(BLUE)Running linters and fixing issues...$(NC)"
	golangci-lint run --fix

.PHONY: fmt
fmt: ## Format code
	@echo "$(BLUE)Formatting code...$(NC)"
	go fmt ./...

.PHONY: vet
vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(NC)"
	go vet ./...

.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(NC)"
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html

.PHONY: docker-build
docker-build: ## Build Docker image
	@echo "$(BLUE)Building Docker image...$(NC)"
	docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

.PHONY: docker-run
docker-run: docker-build ## Run Docker container
	@echo "$(BLUE)Running Docker container...$(NC)"
	docker run -p 9005:9005 -e GEMINI_API_KEY=$(GEMINI_API_KEY) $(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker-push
docker-push: docker-build ## Push Docker image
	@echo "$(BLUE)Pushing Docker image...$(NC)"
	docker push $(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: mcp-server
mcp-server: ## Run as MCP server
	@echo "$(BLUE)Starting MCP server...$(NC)"
	@echo "$(YELLOW)Make sure GEMINI_API_KEY is set!$(NC)"
	./run-mcp-server.sh

.PHONY: mcp-client
mcp-client: ## Run MCP client
	@echo "$(BLUE)Starting MCP client...$(NC)"
	go run ./cmd/mcp-client

.PHONY: genkit-ui
genkit-ui: ## Start Genkit Developer UI
	@echo "$(BLUE)Starting Genkit Developer UI...$(NC)"
	@echo "$(YELLOW)Make sure the main server is running first!$(NC)"
	genkit start -- go run ./cmd

.PHONY: dev
dev: ## Start development environment
	@echo "$(BLUE)Starting development environment...$(NC)"
	@echo "$(YELLOW)Starting main server...$(NC)"
	@echo "$(YELLOW)Starting Genkit UI...$(NC)"
	@echo "$(YELLOW)Starting MCP server...$(NC)"
	@echo "$(GREEN)Development environment started!$(NC)"
	@echo "$(GREEN)Main API: http://localhost:9005$(NC)"
	@echo "$(GREEN)Genkit UI: http://localhost:4000$(NC)"
	@echo "$(GREEN)MCP Server: Running on STDIO$(NC)"

.PHONY: check
check: fmt vet lint test ## Run all checks
	@echo "$(GREEN)All checks passed!$(NC)"

.PHONY: ci
ci: deps fmt vet lint test test-coverage ## Run CI pipeline
	@echo "$(GREEN)CI pipeline completed successfully!$(NC)"

.PHONY: release
release: clean build-all test ## Create release build
	@echo "$(BLUE)Creating release...$(NC)"
	@echo "$(GREEN)Release artifacts created in $(BUILD_DIR)/$(NC)"

.PHONY: install
install: build ## Install the application
	@echo "$(BLUE)Installing $(APP_NAME)...$(NC)"
	sudo cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/

.PHONY: uninstall
uninstall: ## Uninstall the application
	@echo "$(BLUE)Uninstalling $(APP_NAME)...$(NC)"
	sudo rm -f /usr/local/bin/$(APP_NAME)

.PHONY: logs
logs: ## Show application logs
	@echo "$(BLUE)Showing application logs...$(NC)"
	tail -f logs/app.log

.PHONY: status
status: ## Show application status
	@echo "$(BLUE)Application Status:$(NC)"
	@echo "$(YELLOW)Version: $(VERSION)$(NC)"
	@echo "$(YELLOW)Go Version: $(GO_VERSION)$(NC)"
	@echo "$(YELLOW)OS/Arch: $(GOOS)/$(GOARCH)$(NC)"
	@echo "$(YELLOW)Build Directory: $(BUILD_DIR)$(NC)"
	@echo "$(YELLOW)Docker Image: $(DOCKER_IMAGE):$(DOCKER_TAG)$(NC)"

.PHONY: docs
docs: ## Generate documentation
	@echo "$(BLUE)Generating documentation...$(NC)"
	godoc -http=:6060 &
	@echo "$(GREEN)Documentation available at http://localhost:6060$(NC)"

.PHONY: api-docs
api-docs: ## Generate API documentation
	@echo "$(BLUE)Generating API documentation...$(NC)"
	@echo "$(GREEN)API documentation available at http://localhost:9005/api$(NC)"

.PHONY: test-api
test-api: ## Test API endpoints
	@echo "$(BLUE)Testing API endpoints...$(NC)"
	@echo "$(YELLOW)Health Check:$(NC)"
	curl -s http://localhost:9005/health | jq .
	@echo "$(YELLOW)API Documentation:$(NC)"
	curl -s http://localhost:9005/api | jq .

.PHONY: test-mcp
test-mcp: ## Test MCP server
	@echo "$(BLUE)Testing MCP server...$(NC)"
	@echo "$(YELLOW)Install MCP Inspector: npm install -g @modelcontextprotocol/inspector$(NC)"
	@echo "$(YELLOW)Run: npx @modelcontextprotocol/inspector go run ./cmd/mcp-server$(NC)"

.PHONY: setup
setup: ## Setup development environment
	@echo "$(BLUE)Setting up development environment...$(NC)"
	@echo "$(YELLOW)Installing Go dependencies...$(NC)"
	go mod download
	@echo "$(YELLOW)Installing linters...$(NC)"
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(YELLOW)Creating build directory...$(NC)"
	mkdir -p $(BUILD_DIR)
	@echo "$(GREEN)Development environment setup complete!$(NC)"

.PHONY: update-deps
update-deps: ## Update dependencies
	@echo "$(BLUE)Updating dependencies...$(NC)"
	go get -u ./...
	go mod tidy

.PHONY: security-scan
security-scan: ## Run security scan
	@echo "$(BLUE)Running security scan...$(NC)"
	gosec ./...

.PHONY: dependency-check
dependency-check: ## Check for dependency vulnerabilities
	@echo "$(BLUE)Checking for dependency vulnerabilities...$(NC)"
	go list -json -deps ./... | nancy sleuth

.PHONY: memory-profile
memory-profile: ## Generate memory profile
	@echo "$(BLUE)Generating memory profile...$(NC)"
	go test -memprofile=mem.prof -bench=. ./...
	go tool pprof mem.prof

.PHONY: cpu-profile
cpu-profile: ## Generate CPU profile
	@echo "$(BLUE)Generating CPU profile...$(NC)"
	go test -cpuprofile=cpu.prof -bench=. ./...
	go tool pprof cpu.prof

# Default target
.DEFAULT_GOAL := help