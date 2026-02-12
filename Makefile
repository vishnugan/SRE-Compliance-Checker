.PHONY: help build run test clean deps lint format install-tools

# Variables
BINARY_NAME=sre-compliance-checker
GO=go
MAIN_PKG=.

help:
	@echo "SRE Compliance Checker - Development Commands"
	@echo ""
	@echo "Usage:"
	@echo "  make build         Build the application binary"
	@echo "  make run           Run the application"
	@echo "  make test          Run tests"
	@echo "  make clean         Clean build artifacts"
	@echo "  make deps          Download and tidy dependencies"
	@echo "  make fmt           Format code with gofmt"
	@echo "  make lint          Run golangci-lint"
	@echo "  make vet           Run go vet"
	@echo ""

build:
	@echo "Building $(BINARY_NAME)..."
	@$(GO) build -o $(BINARY_NAME) -v $(MAIN_PKG)
	@echo "✓ Build complete: ./$(BINARY_NAME)"

run:
	@echo "Starting SRE Compliance Checker..."
	@$(GO) run $(MAIN_PKG)

test:
	@echo "Running tests..."
	@$(GO) test -v -race -coverprofile=coverage.out ./...
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "✓ Coverage report: coverage.html"

clean:
	@echo "Cleaning build artifacts..."
	@$(GO) clean
	@rm -f $(BINARY_NAME)
	@rm -f coverage.out coverage.html
	@echo "✓ Clean complete"

deps:
	@echo "Downloading dependencies..."
	@$(GO) mod download
	@$(GO) mod tidy
	@echo "✓ Dependencies updated"

fmt:
	@echo "Formatting code..."
	@$(GO) fmt ./...
	@echo "✓ Code formatted"

vet:
	@echo "Running go vet..."
	@$(GO) vet ./...
	@echo "✓ Vet checks passed"

lint:
	@echo "Running golangci-lint..."
	@golangci-lint run ./...

install-tools:
	@echo "Installing development tools..."
	@$(GO) install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✓ Tools installed"

dev: deps build
	@echo "✓ Development setup complete"
	@echo "Run 'make run' to start the server"
