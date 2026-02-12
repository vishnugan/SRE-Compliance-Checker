#!/bin/bash
# Setup script for SRE Compliance Checker

set -e

echo "🚀 SRE Compliance Checker - Setup"
echo "========================================"
echo ""

# Check Go version
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.24 or higher."
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}')
echo "✓ Go version: $GO_VERSION"

# Download dependencies
echo ""
echo "📦 Downloading dependencies..."
go mod download
go mod tidy
echo "✓ Dependencies downloaded"

# Check if config.yaml exists
if [ ! -f "config.yaml" ]; then
    echo ""
    echo "⚠️  config.yaml not found. Using default template."
    echo "   Please update it with your GitHub App credentials."
fi

# Check if private key exists
if [ ! -f "github_app_key.pem" ]; then
    echo ""
    echo "⚠️  github_app_key.pem not found."
    echo "   Please download your GitHub App's private key and place it here."
fi

# Build the application
echo ""
echo "🔨 Building application..."
go build -o sre-compliance-checker -v
echo "✓ Build complete"

echo ""
echo "========================================"
echo "✅ Setup complete!"
echo ""
echo "Next steps:"
echo "1. Update config.yaml with your GitHub App credentials"
echo "2. Place your github_app_key.pem in the project root"
echo "3. Run: go run main.go"
echo ""
echo "Dashboard: http://localhost:8080/login"
echo "Webhook: http://localhost:8080/webhook"
