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
FRANCOIS_BINARY_NAME="francois"
INSTALL_DIR="/usr/local/bin"
INSTALL_FRANCOIS=""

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
    local francois_download_url="https://github.com/alpamayo-solutions/franzgit/releases/download/${version}/francois-${platform}"

    echo -e "${BLUE}🚀 Installing franzgit ${version} for ${platform}...${NC}"

    # Create temporary directory
    local temp_dir=$(mktemp -d)
    cd "$temp_dir"

    # Download franzgit binary
    echo -e "${YELLOW}📥 Downloading franzgit binary...${NC}"
    if command -v curl &> /dev/null; then
        curl -L -o "$BINARY_NAME" "$download_url"
    else
        wget -O "$BINARY_NAME" "$download_url"
    fi

    # Make binary executable
    chmod +x "$BINARY_NAME"

    # Download francois if requested
    if [ "$INSTALL_FRANCOIS" = "yes" ]; then
        echo -e "${YELLOW}📥 Downloading francois binary...${NC}"
        if command -v curl &> /dev/null; then
            curl -L -o "$FRANCOIS_BINARY_NAME" "$francois_download_url"
        else
            wget -O "$FRANCOIS_BINARY_NAME" "$francois_download_url"
        fi
        chmod +x "$FRANCOIS_BINARY_NAME"
    fi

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

    # Install binaries
    echo -e "${YELLOW}📦 Installing to $install_path...${NC}"
    if [ ! -w "$install_path" ]; then
        echo -e "${YELLOW}🔐 Need sudo permission to install to $install_path${NC}"
        sudo cp "$BINARY_NAME" "$install_path/"
        if [ "$INSTALL_FRANCOIS" = "yes" ]; then
            sudo cp "$FRANCOIS_BINARY_NAME" "$install_path/"
        fi
    else
        cp "$BINARY_NAME" "$install_path/"
        if [ "$INSTALL_FRANCOIS" = "yes" ]; then
            cp "$FRANCOIS_BINARY_NAME" "$install_path/"
        fi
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

    # Build franzgit
    echo -e "${YELLOW}🔨 Building franzgit...${NC}"
    go mod tidy
    go build -o "$BINARY_NAME" .

    # Build francois if requested
    if [ "$INSTALL_FRANCOIS" = "yes" ]; then
        echo -e "${YELLOW}🔨 Building francois...${NC}"
        go build -o "$FRANCOIS_BINARY_NAME" ./cmd/francois
    fi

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

    # Install binaries
    echo -e "${YELLOW}📦 Installing to $install_path...${NC}"
    if [ ! -w "$install_path" ]; then
        echo -e "${YELLOW}🔐 Need sudo permission to install to $install_path${NC}"
        sudo cp "$BINARY_NAME" "$install_path/"
        if [ "$INSTALL_FRANCOIS" = "yes" ]; then
            sudo cp "$FRANCOIS_BINARY_NAME" "$install_path/"
        fi
    else
        cp "$BINARY_NAME" "$install_path/"
        if [ "$INSTALL_FRANCOIS" = "yes" ]; then
            cp "$FRANCOIS_BINARY_NAME" "$install_path/"
        fi
    fi

    # Cleanup
    cd /
    rm -rf "$temp_dir"
}

# Ask about francois installation
ask_francois() {
    echo ""
    echo -e "${BLUE}Would you also like to install francois (agentic workflow tools)?${NC}"
    echo "francois provides commands for managing Claude Code agent workflows:"
    echo "  - francois init        # Initialize AGENTS.md/CLAUDE.md files"
    echo "  - francois worktree    # Create agent worktrees"
    echo "  - francois merge-agent # Merge and cleanup agent branches"
    echo ""
    read -p "Install francois? [y/N] " response
    case "$response" in
        [yY][eE][sS]|[yY])
            INSTALL_FRANCOIS="yes"
            ;;
        *)
            INSTALL_FRANCOIS="no"
            ;;
    esac
}

# Main installation function
main() {
    echo -e "${BLUE}🚀 Installing franzgit...${NC}"

    # Ask about francois
    ask_francois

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
        echo "  franzgit checkout  # Checkout branch across repos"
        echo "  franzgit stash     # Stash changes across repos"
        echo "  franzgit --help    # Show all options"
        echo ""
        echo "The tool will automatically scan repositories in the current directory"
        echo "or you can specify a custom path: franzgit status /path/to/repos"
    else
        echo -e "${RED}❌ Installation failed. Please check permissions.${NC}"
        exit 1
    fi

    # Verify francois installation if requested
    if [ "$INSTALL_FRANCOIS" = "yes" ]; then
        if command -v francois &> /dev/null; then
            echo ""
            echo -e "${GREEN}✅ francois installed successfully!${NC}"
            echo ""
            echo "Usage:"
            echo "  francois init         # Initialize AGENTS.md/CLAUDE.md files"
            echo "  francois worktree add # Create agent worktrees"
            echo "  francois worktree list # List agent worktrees"
            echo "  francois merge-agent  # Merge and cleanup agent branches"
            echo "  francois --help       # Show all options"
        else
            echo -e "${RED}❌ francois installation failed. Please check permissions.${NC}"
        fi
    fi
}

# Run main function
main "$@"