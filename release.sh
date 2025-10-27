#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Check if version argument is provided
if [ $# -eq 0 ]; then
    echo -e "${RED}❌ Please provide a version number${NC}"
    echo "Usage: $0 <version>"
    echo "Example: $0 1.0.0"
    exit 1
fi

VERSION="$1"

# Validate version format (basic check)
if [[ ! $VERSION =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo -e "${RED}❌ Invalid version format. Use semantic versioning (e.g., 1.0.0)${NC}"
    exit 1
fi

echo -e "${BLUE}🚀 Creating release v${VERSION}...${NC}"

# Check if we're in a git repository
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    echo -e "${RED}❌ Not in a git repository${NC}"
    exit 1
fi

# Check if there are uncommitted changes
if ! git diff-index --quiet HEAD --; then
    echo -e "${RED}❌ There are uncommitted changes. Please commit or stash them first.${NC}"
    exit 1
fi

# Check if tag already exists
if git rev-parse "v${VERSION}" > /dev/null 2>&1; then
    echo -e "${RED}❌ Tag v${VERSION} already exists${NC}"
    exit 1
fi

# Create and push tag
echo -e "${YELLOW}📝 Creating tag v${VERSION}...${NC}"
git tag "v${VERSION}"

echo -e "${YELLOW}📤 Pushing tag to remote...${NC}"
git push origin "v${VERSION}"

echo -e "${GREEN}✅ Release v${VERSION} created successfully!${NC}"
echo ""
echo "The GitHub Actions workflow will now:"
echo "  - Build binaries for all platforms"
echo "  - Create a GitHub release"
echo "  - Upload the binaries"
echo ""
echo "You can monitor the progress at:"
echo "  https://github.com/alpamayo-solutions/franzgit/actions"
