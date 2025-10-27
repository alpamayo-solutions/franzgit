#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🗑️ Uninstalling franzgit...${NC}"

# Find franzgit binary
FRANZGIT_PATH=$(which franzgit 2>/dev/null || echo "")

if [ -z "$FRANZGIT_PATH" ]; then
    echo -e "${YELLOW}⚠️ franzgit is not installed or not found in PATH${NC}"
    echo "No action needed."
    exit 0
fi

echo -e "${YELLOW}📍 Found franzgit at: $FRANZGIT_PATH${NC}"

# Check if we have permission to remove the file
if [ -w "$FRANZGIT_PATH" ]; then
    echo -e "${YELLOW}🗑️ Removing franzgit...${NC}"
    rm "$FRANZGIT_PATH"
else
    echo -e "${YELLOW}🔐 Need sudo permission to remove franzgit${NC}"
    sudo rm "$FRANZGIT_PATH"
fi

# Verify removal
if ! command -v franzgit &> /dev/null; then
    echo -e "${GREEN}✅ franzgit uninstalled successfully!${NC}"
else
    echo -e "${RED}❌ Failed to uninstall franzgit${NC}"
    exit 1
fi

# Check for any remaining franzgit files in common locations
echo -e "${YELLOW}🔍 Checking for any remaining franzgit files...${NC}"

# Common installation locations
LOCATIONS=(
    "/usr/local/bin/franzgit"
    "/usr/bin/franzgit"
    "$HOME/.local/bin/franzgit"
    "$(brew --prefix 2>/dev/null)/bin/franzgit"
)

REMAINING_FILES=()
for location in "${LOCATIONS[@]}"; do
    if [ -f "$location" ]; then
        REMAINING_FILES+=("$location")
    fi
done

if [ ${#REMAINING_FILES[@]} -gt 0 ]; then
    echo -e "${YELLOW}⚠️ Found additional franzgit files:${NC}"
    for file in "${REMAINING_FILES[@]}"; do
        echo "  - $file"
    done
    echo ""
    echo "You may want to remove these manually:"
    for file in "${REMAINING_FILES[@]}"; do
        if [ -w "$file" ]; then
            echo "  rm $file"
        else
            echo "  sudo rm $file"
        fi
    done
else
    echo -e "${GREEN}✅ No additional franzgit files found${NC}"
fi

echo ""
echo -e "${GREEN}🎉 Uninstall completed!${NC}"
