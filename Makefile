.PHONY: build clean install test run run-clean help lint deps

BINARY_NAME=gocleaner
BUILD_DIR=bin
CMD_DIR=cmd/docker-cleaner

help:
	@echo "Docker Cleaner - Makefile commands:"
	@echo "  make build       - Build the binary"
	@echo "  make test        - Run tests"
	@echo "  make lint        - Run linter (golangci-lint)"
	@echo "  make deps        - Update dependencies"
	@echo "  make run         - Build and run scan"
	@echo "  make run-clean   - Build and run interactive cleanup"
	@echo "  make install     - Install to /usr/local/bin"
	@echo "  make clean       - Remove build artifacts"

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "✓ Built: $(BUILD_DIR)/$(BINARY_NAME)"

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@go clean
	@echo "✓ Cleaned"

install:
	@echo "Installing..."
	@if [ ! -f $(BUILD_DIR)/$(BINARY_NAME) ]; then \
		echo "Error: Binary not found. Run 'make build' first."; \
		exit 1; \
	fi
	@cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "✓ Installed to /usr/local/bin/$(BINARY_NAME)"

run: build
	@$(BUILD_DIR)/$(BINARY_NAME)

run-clean: build
	@$(BUILD_DIR)/$(BINARY_NAME) clean

test:
	@echo "Running tests..."
	@go test -v ./...
	@echo "✓ Tests completed"

lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
		echo "✓ Lint completed"; \
	else \
		echo "golangci-lint not installed. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
		golangci-lint run ./...; \
		echo "✓ Lint completed"; \
	fi

deps:
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy
	@go mod verify
	@echo "✓ Dependencies updated"
