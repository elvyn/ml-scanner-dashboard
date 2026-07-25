BINARY_NAME=ml-agent-dashboard
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

LDFLAGS=-ldflags "-s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

.PHONY: all build run clean tidy

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	go build $(LDFLAGS) -o $(BINARY_NAME) .

run: build
	@echo "Starting server on :8080..."
	./$(BINARY_NAME)

tidy:
	go mod tidy

clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	rm -f *.db
	go clean

help:
	@echo "ML Agent Dashboard"
	@echo ""
	@echo "Targets:"
	@echo "  build   - Build the server binary"
	@echo "  run     - Build and start server on :8080"
	@echo "  tidy    - Run go mod tidy"
	@echo "  clean   - Remove build artifacts"
	@echo "  help    - Show this help"
