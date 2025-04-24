# Project variables
BINARY_API = forum_api
BINARY_WEB = forum_web
MAIN_API = ./cmd/api
MAIN_WEB = ./cmd/web
BUILD_DIR = ./build

# Environment variables
ENV_FILE = .env

# Go commands
GO = go
GOBUILD = $(GO) build
GOTEST = $(GO) test
GOMOD = $(GO) mod

# Build flags
BUILD_FLAGS = -v

# Testing flags
TEST_FLAGS = -v

.PHONY: all build build-api build-web test clean run-api run-web run dev deps help

# Default target
all: clean build

# Build both binaries
build: build-api build-web

# Build the API server binary
build-api:
	@echo "Building API server..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_API) $(MAIN_API)

# Build the web server binary
build-web:
	@echo "Building web server..."
	@mkdir -p $(BUILD_DIR)
	$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(BINARY_WEB) $(MAIN_WEB)

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) $(TEST_FLAGS) ./internal/api/repositories/...
	$(GOTEST) $(TEST_FLAGS) ./internal/api/utils/...

# Clean build artifacts
clean:
	@echo "Cleaning build directory..."
	@rm -rf $(BUILD_DIR)

# Run the API server
run-api: build-api
	@echo "Running API server..."
	@$(BUILD_DIR)/$(BINARY_API)

# Run the web server
run-web: build-web
	@echo "Running web server..."
	@$(BUILD_DIR)/$(BINARY_WEB)

# Run both servers in development mode
run: build
	@echo "Running both servers..."
	@($(BUILD_DIR)/$(BINARY_API) &)
	@$(BUILD_DIR)/$(BINARY_WEB)

# Run both servers in development mode
dev:
	@echo "Running both servers in development mode..."
	@trap 'echo "\nShutting down servers..." && exit 0' INT; \
	($(GO) run $(MAIN_API) &) && \
	$(GO) run $(MAIN_WEB)

# Install dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download

# Show help
help:
	@echo "Available targets:"
	@echo "  all        - Build all binaries (default)"
	@echo "  build      - Build API and web server binaries"
	@echo "  build-api  - Build API server binary"
	@echo "  build-web  - Build web server binary"
	@echo "  test       - Run tests"
	@echo "  clean      - Remove build artifacts"
	@echo "  run-api    - Build and run API server"
	@echo "  run-web    - Build and run web server"
	@echo "  run        - Build and run both servers"
	@echo "  dev        - Run both servers without building binaries"
	@echo "  deps       - Download dependencies"
	@echo "  help       - Show this help"