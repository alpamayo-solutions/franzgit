#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}🧪 Testing franzgit installation...${NC}"

# Test if franzgit is installed
if ! command -v franzgit &> /dev/null; then
    echo -e "${RED}❌ franzgit is not installed or not in PATH${NC}"
    exit 1
fi

echo -e "${GREEN}✅ franzgit is installed${NC}"

# Test help command
echo -e "${YELLOW}📋 Testing help command...${NC}"
if franzgit --help &> /dev/null; then
    echo -e "${GREEN}✅ Help command works${NC}"
else
    echo -e "${RED}❌ Help command failed${NC}"
    exit 1
fi

# Test version (if available)
echo -e "${YELLOW}📋 Testing version command...${NC}"
if franzgit version &> /dev/null; then
    echo -e "${GREEN}✅ Version command works${NC}"
else
    echo -e "${YELLOW}⚠️ Version command not available (this is OK)${NC}"
fi

# Test status command in a temporary directory
echo -e "${YELLOW}📋 Testing status command...${NC}"
temp_dir=$(mktemp -d)
cd "$temp_dir"

# Create a test git repository
mkdir test-repo
cd test-repo
git init
echo "test" > test.txt
git add test.txt
git commit -m "Initial commit"

cd ..

# Test franzgit status
if franzgit status &> /dev/null; then
    echo -e "${GREEN}✅ Status command works${NC}"
else
    echo -e "${RED}❌ Status command failed${NC}"
    cd /
    rm -rf "$temp_dir"
    exit 1
fi

# Cleanup
cd /
rm -rf "$temp_dir"

echo -e "${GREEN}🎉 All tests passed! franzgit is working correctly.${NC}"
echo ""
echo "You can now use franzgit:"
echo "  franzgit status    # Check status of all repositories"
echo "  franzgit pull      # Pull latest changes"
echo "  franzgit update-requirements  # Update requirements.txt files"
echo "  franzgit --help    # Show all options"
