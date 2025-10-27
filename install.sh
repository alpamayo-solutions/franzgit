#!/bin/bash
# One-liner install script for franzgit
# Usage: curl -fsSL https://raw.githubusercontent.com/till/franzgit/main/install.sh | bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
REPO_URL="https://github.com/alpamayo-solutions/franzgit"
BINARY_NAME="franzgit"
INSTALL_DIR="/usr/local/bin"

# Detect OS and architecture
detect_platform() {
    local os arch
    case "$(uname -s)" in
        Linux*)     os="linux" ;;
        Darwin*)    os="darwin" ;;
        CYGWIN*|MINGW32*|MSYS*|MINGW*) os="windows" ;;
        *)          echo -e "${RED}❌ Unsupported operating system: $(uname -s)${NC}"; exit 1 ;;
    esac
    
    case "$(uname -m)" in
        x86_64|amd64)   arch="amd64" ;;
        arm64|aarch64) arch="arm64" ;;
        *)              echo -e "${RED}❌ Unsupported architecture: $(uname -m)${NC}"; exit 1 ;;
    esac
    
    echo "${os}-${arch}"
}

# Get latest release version
get_latest_version() {
    local version
    if command -v curl &> /dev/null; then
        version=$(curl -s "https://api.github.com/repos/alpamayo-solutions/franzgit/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    elif command -v wget &> /dev/null; then
        version=$(wget -qO- "https://api.github.com/repos/alpamayo-solutions/franzgit/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
    else
        echo -e "${RED}❌ Neither curl nor wget found. Please install one of them.${NC}"
        exit 1
    fi
    
    if [ -z "$version" ]; then
        echo -e "${RED}❌ Failed to get latest version${NC}"
        exit 1
    fi
    
    echo "$version"
}

# Download and install binary
install_binary() {
    local platform="$1"
    local version="$2"
    local download_url="https://github.com/alpamayo-solutions/franzgit/releases/download/${version}/franzgit-${platform}"
    
    echo -e "${BLUE}🚀 Installing franzgit ${version} for ${platform}...${NC}"
    
    # Create temporary directory
    local temp_dir=$(mktemp -d)
    cd "$temp_dir"
    
    # Download binary
    echo -e "${YELLOW}📥 Downloading binary...${NC}"
    if command -v curl &> /dev/null; then
        curl -L -o "$BINARY_NAME" "$download_url"
    else
        wget -O "$BINARY_NAME" "$download_url"
    fi
    
    # Make binary executable
    chmod +x "$BINARY_NAME"
    
    # Determine install directory
    local install_path="$INSTALL_DIR"
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        if command -v brew &> /dev/null; then
            install_path="$(brew --prefix)/bin"
        else
            install_path="/usr/local/bin"
        fi
    fi
    
    # Install binary
    echo -e "${YELLOW}📦 Installing to $install_path...${NC}"
    if [ ! -w "$install_path" ]; then
        echo -e "${YELLOW}🔐 Need sudo permission to install to $install_path${NC}"
        sudo cp "$BINARY_NAME" "$install_path/"
    else
        cp "$BINARY_NAME" "$install_path/"
    fi
    
    # Cleanup
    cd /
    rm -rf "$temp_dir"
}

# Fallback: build from source
build_from_source() {
    echo -e "${YELLOW}📦 Building from source...${NC}"
    
    # Create temporary directory
    local temp_dir=$(mktemp -d)
    cd "$temp_dir"
    
    # Clone repository
    echo -e "${YELLOW}📥 Cloning repository...${NC}"
    git clone "$REPO_URL.git" franzgit
    cd franzgit
    
    # Check if Go is installed
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go is not installed. Please install Go first.${NC}"
        echo "Visit: https://golang.org/doc/install"
        exit 1
    fi
    
    # Build
    echo -e "${YELLOW}🔨 Building franzgit...${NC}"
    go mod tidy
    go build -o "$BINARY_NAME" .
    
    # Determine install directory
    local install_path="$INSTALL_DIR"
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        if command -v brew &> /dev/null; then
            install_path="$(brew --prefix)/bin"
        else
            install_path="/usr/local/bin"
        fi
    fi
    
    # Install binary
    echo -e "${YELLOW}📦 Installing to $install_path...${NC}"
    if [ ! -w "$install_path" ]; then
        echo -e "${YELLOW}🔐 Need sudo permission to install to $install_path${NC}"
        sudo cp "$BINARY_NAME" "$install_path/"
    else
        cp "$BINARY_NAME" "$install_path/"
    fi
    
    # Cleanup
    cd /
    rm -rf "$temp_dir"
}

# Main installation function
main() {
    echo -e "${BLUE}🚀 Installing franzgit...${NC}"
    
    # Detect platform
    local platform
    platform=$(detect_platform)
    
    # Try to get latest version and install binary
    if command -v curl &> /dev/null || command -v wget &> /dev/null; then
        local version
        version=$(get_latest_version)
        
        if [ -n "$version" ]; then
            install_binary "$platform" "$version"
        else
            echo -e "${YELLOW}⚠️ Failed to get latest version, building from source...${NC}"
            build_from_source
        fi
    else
        echo -e "${YELLOW}⚠️ No download tool found, building from source...${NC}"
        build_from_source
    fi
    
    # Verify installation
    if command -v franzgit &> /dev/null; then
        echo -e "${GREEN}✅ franzgit installed successfully!${NC}"
        echo ""
        echo "Usage:"
        echo "  franzgit status    # Check status of all repositories"
        echo "  franzgit pull      # Pull latest changes"
        echo "  franzgit update-requirements  # Update requirements.txt files"
        echo "  franzgit --help    # Show all options"
        echo ""
        echo "The tool will automatically scan repositories in the current directory"
        echo "or you can specify a custom path: franzgit status /path/to/repos"
    else
        echo -e "${RED}❌ Installation failed. Please check permissions.${NC}"
        exit 1
    fi
}

# Run main function
main "$@"