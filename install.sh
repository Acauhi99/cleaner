#!/bin/bash
set -e

echo "🚀 Docker Cleaner - Installation Script"
echo "========================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed"
    echo "Please install Go 1.25+ from https://go.dev/dl/"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo "✓ Go $GO_VERSION detected"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed"
    echo "Please install Docker from https://docs.docker.com/get-docker/"
    exit 1
fi

echo "✓ Docker detected"

# Check if Docker daemon is running
if ! docker info &> /dev/null; then
    echo "❌ Docker daemon is not running"
    echo "Please start Docker daemon"
    exit 1
fi

echo "✓ Docker daemon is running"
echo ""

# Install dependencies
echo "📦 Installing dependencies..."
go mod download
echo "✓ Dependencies installed"
echo ""

# Build binary
echo "🔨 Building binary..."
make build
echo "✓ Binary built successfully"
echo ""

# Run tests
echo "🧪 Running tests..."
make test
echo "✓ Tests passed"
echo ""

echo "✅ Installation completed!"
echo ""
echo "Usage:"
echo "  ./bin/gocleaner        # Scan resources"
echo "  ./bin/gocleaner clean  # Interactive cleanup"
echo "  ./bin/gocleaner --help # Show help"
echo ""
echo "Optional: Install globally"
echo "  sudo make install      # Install to /usr/local/bin"
echo "  gocleaner clean        # Use globally after install"
