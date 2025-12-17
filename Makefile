.PHONY: all build clean test test-e2e

# Default target
all: build

# Build all binaries
build:
	@echo "Building binaries..."
	@mkdir -p bin
	go build -o bin/websearch .
	go build -o bin/websearch_query ./cmd/websearch_query
	go build -o bin/websearch_open_link ./cmd/websearch_open_link
	@echo "Build complete. Binaries in bin/"

# Run unit tests
test:
	go test ./search/...

# Run End-to-End tests
test-e2e: build
	@echo "Running E2E tests..."
	go test -v ./tests/e2e/...

# Run comprehensive suite
test-suite: build
	@echo "Running comprehensive suite..."
	go test -v ./tests/suite/...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin
	@echo "Clean complete."
