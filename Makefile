# ABOUTME: Standard Go development commands for the blog project
# ABOUTME: Provides consistent build, test, and development workflows

.PHONY: test build run clean lint fmt help

# Default target
all: fmt lint test build

# Format code
fmt:
	goimports -w .
	gofmt -w .

# Lint
lint:
	go vet ./...

# Test
test:
	go test -v -race -cover ./...

# Test with integration tests (when we add them)
test-integration:
	go test -v -race -tags=integration ./...

# Build
build:
	go build -o bin/blog ./cmd/blog

# Run locally
run:
	go run ./cmd/blog

# Clean
clean:
	rm -rf bin/

# Development - build and restart
dev: build
	./bin/blog

# Show help
help:
	@echo "Available targets:"
	@echo "  all       - Format, lint, test, and build"
	@echo "  fmt       - Format code with goimports and gofmt"
	@echo "  lint      - Run go vet"
	@echo "  test      - Run tests with race detection and coverage"
	@echo "  build     - Build the blog binary"
	@echo "  run       - Run the application directly"
	@echo "  dev       - Build and run the binary"
	@echo "  clean     - Remove build artifacts"
	@echo "  help      - Show this help message"