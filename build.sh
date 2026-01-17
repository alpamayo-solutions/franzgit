#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🔧 Building franzgit and francois...${NC}"

# Get the directory where the script is located
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
cd "$SCRIPT_DIR"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed. Please install Go first.${NC}"
    echo "Visit: https://golang.org/doc/install"
    exit 1
fi

# Download dependencies
echo -e "${YELLOW}📦 Downloading dependencies...${NC}"
go mod tidy

# Build for current platform
echo -e "${YELLOW}🔨 Building franzgit for current platform...${NC}"
go build -o franzgit .

echo -e "${YELLOW}🔨 Building francois for current platform...${NC}"
go build -o francois ./cmd/francois

# Build for multiple platforms
echo -e "${YELLOW}🌍 Building for multiple platforms...${NC}"

# Create dist directory
mkdir -p dist

# Build franzgit for different platforms
echo -e "${YELLOW}   Building franzgit...${NC}"
GOOS=linux GOARCH=amd64 go build -o dist/franzgit-linux-amd64 .
GOOS=darwin GOARCH=amd64 go build -o dist/franzgit-darwin-amd64 .
GOOS=darwin GOARCH=arm64 go build -o dist/franzgit-darwin-arm64 .
GOOS=windows GOARCH=amd64 go build -o dist/franzgit-windows-amd64.exe .

# Build francois for different platforms
echo -e "${YELLOW}   Building francois...${NC}"
GOOS=linux GOARCH=amd64 go build -o dist/francois-linux-amd64 ./cmd/francois
GOOS=darwin GOARCH=amd64 go build -o dist/francois-darwin-amd64 ./cmd/francois
GOOS=darwin GOARCH=arm64 go build -o dist/francois-darwin-arm64 ./cmd/francois
GOOS=windows GOARCH=amd64 go build -o dist/francois-windows-amd64.exe ./cmd/francois

echo -e "${GREEN}✅ Build completed successfully!${NC}"
echo ""
echo "Built binaries:"
echo "  franzgit:"
echo "    - franzgit (current platform)"
echo "    - dist/franzgit-linux-amd64"
echo "    - dist/franzgit-darwin-amd64"
echo "    - dist/franzgit-darwin-arm64"
echo "    - dist/franzgit-windows-amd64.exe"
echo ""
echo "  francois (agentic workflow tools):"
echo "    - francois (current platform)"
echo "    - dist/francois-linux-amd64"
echo "    - dist/francois-darwin-amd64"
echo "    - dist/francois-darwin-arm64"
echo "    - dist/francois-windows-amd64.exe"
echo ""
echo "To install globally, run:"
echo "  sudo cp franzgit francois /usr/local/bin/"
