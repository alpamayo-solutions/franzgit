# AGENTS.md

This file provides guidance to AI coding agents when working with code in this repository.

## Project Overview

FranzGit is a Go CLI tool for managing multiple Git repositories. It provides bulk operations like pulling, status checking, and requirements.txt updates across repositories, plus Azure DevOps integration for PR checking and project cloning.

## Build Commands

```bash
# Build for current platform
go build -o franzgit .

# Build all platforms (creates dist/ folder)
./build.sh

# Run directly without building
go run . <command>

# Install dependencies
go mod tidy
```

## Architecture

Single-file Go application (`main.go`) using Cobra for CLI command handling.

**Commands:**
- `status [path]` - Check git status across all repos in a directory
- `pull [path]` - Pull latest changes from all repos
- `update-requirements [path]` - Commit and push requirements.txt changes
- `check-prs <branch>` - List Azure DevOps PRs targeting a branch
- `clone-devops-project <path>` - Clone all repos from an Azure DevOps project

**Key patterns:**
- Repositories prefixed with `ARCHIVED_` are automatically skipped
- Commands default to current directory if no path provided
- `-v` / `--verbose` flag enables detailed output on all commands
- Azure DevOps commands require `az` CLI with azure-devops extension

**Key types:**
- `RepoStatus` - Holds repository state (name, branch, status, ahead/behind counts)
- `RepoStats` - Aggregate counts across all scanned repos
