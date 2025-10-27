# FranzGit

A comprehensive Go-based CLI tool that provides git pull, status checking, and requirements update functionality across multiple repositories. This tool replaces the bash scripts `pull-all.sh`, `git-status.sh`, and `update-requirements.sh` with a single, cross-platform executable.

## Features

- **Pull Command**: Pull latest changes from all Git repositories
- **Status Command**: Check status of all Git repositories with detailed reporting
- **Update Command**: Update requirements.txt files in all repositories
- **Cross-platform**: Works on Linux, macOS, and Windows
- **Verbose Mode**: Detailed output for debugging
- **Smart Repository Detection**: Automatically skips archived repositories (prefixed with `ARCHIVED_`)

## Installation

### Option 1: One-Line Install (Recommended)

Install franzgit directly from GitHub with a single command:

```bash
# Install latest release
curl -fsSL https://raw.githubusercontent.com/alpamayo-solutions/franzgit/main/install.sh | bash
```

This script will:
- Automatically detect your OS and architecture
- Download the appropriate pre-built binary
- Install it to your system PATH
- Fall back to building from source if needed

### Option 2: Download Pre-built Binaries

Download the latest release for your platform from [GitHub Releases](https://github.com/alpamayo-solutions/franzgit/releases):

- **Linux (x64)**: `franzgit-linux-amd64`
- **macOS (Intel)**: `franzgit-darwin-amd64`
- **macOS (Apple Silicon)**: `franzgit-darwin-arm64`
- **Windows (x64)**: `franzgit-windows-amd64.exe`

After downloading, make it executable and move to your PATH:

```bash
# Linux/macOS
chmod +x franzgit-linux-amd64
sudo mv franzgit-linux-amd64 /usr/local/bin/franzgit

# macOS (Apple Silicon)
chmod +x franzgit-darwin-arm64
sudo mv franzgit-darwin-arm64 /usr/local/bin/franzgit
```

### Option 3: Build from Source

```bash
# Clone the repository
git clone https://github.com/alpamayo-solutions/franzgit.git
cd franzgit

# Make the build script executable
chmod +x build.sh

# Build the tool
./build.sh

# Install globally (optional)
sudo cp franzgit /usr/local/bin/
```

### Option 4: Install via Homebrew (macOS)

```bash
# Install from source (requires Go)
brew install --build-from-source alpamayo-solutions/franzgit/franzgit
```

## Uninstallation

To remove franzgit from your system:

```bash
# Uninstall franzgit
curl -fsSL https://raw.githubusercontent.com/alpamayo-solutions/franzgit/main/uninstall.sh | bash
```

Or if you have the repository locally:

```bash
./uninstall.sh
```

The uninstall script will:
- Find and remove the franzgit binary
- Check for any remaining franzgit files in common locations
- Provide instructions for manual cleanup if needed

## Usage

### Basic Commands

```bash
# Check status of all repositories (default: current directory)
franzgit status

# Pull latest changes from all repositories
franzgit pull

# Update requirements.txt in all repositories
franzgit update

# Specify a custom path
franzgit status /path/to/repositories
franzgit pull /path/to/repositories
franzgit update /path/to/repositories
```

### Verbose Mode

Add the `-v` or `--verbose` flag for detailed output:

```bash
franzgit status -v
franzgit pull -v
franzgit update -v

franzgit check-prs main --org alpamayo-solutions --project composable-edge-node
franzgit clone-devops-project /path/to/new/folder --org alpamayo-solutions --project composable-edge-node
```

### Help

```bash
# General help
franzgit --help

# Command-specific help
franzgit status --help
franzgit pull --help
franzgit update --help
```

## Commands

### Status Command

Shows the status of all Git repositories including:
- Current branch
- Sync status with remote
- Local changes
- Commits ahead/behind

**Status Types:**
- 🔶 **MODIFIED**: Local changes not committed
- ⚠️ **DIVERGED**: Local branch has diverged from remote
- ⬇️ **BEHIND**: Remote has commits that local doesn't have
- ⬆️ **AHEAD**: Local has commits that remote doesn't have
- ✅ **UP-TO-DATE**: In sync with remote

### Pull Command

Pulls the latest changes from all Git repositories. Skips archived repositories automatically.

### Update Command

Commits and pushes changes to `requirements.txt` files in all repositories that have them. Skips repositories without `requirements.txt` files.

### Check PRs Command

Lists Azure DevOps pull requests targeting a specific branch across all repositories in a project.

```bash
franzgit check-prs <target-branch> [--org <org>] [--project <project>] [-v]
```

### Clone DevOps Project Command

Clones all repositories from an Azure DevOps project into a new folder, skipping archived repositories.

```bash
franzgit clone-devops-project <path> [--org <org>] [--project <project>] [-v]
```

## Configuration

The tool automatically detects the root directory:
- If no path is specified, it uses the current directory
- You can specify a custom path as an argument
- The tool scans all subdirectories for Git repositories

## Examples

```bash
# Check status of all repositories in the current directory
franzgit status

# Pull changes from all repositories in a specific directory
franzgit pull /path/to/my/repos

# Update requirements with verbose output
franzgit update -v

# Check status of a specific directory
franzgit status /Users/username/projects
```

## Error Handling

The tool provides clear error messages and continues processing other repositories even if some fail. Use verbose mode (`-v`) to see detailed error information.

## Requirements

- Go 1.21 or later (for building from source)
- Git installed and configured
- SSH keys set up for Git operations (if using SSH)

## Releases

Franzgit uses semantic versioning and releases are automatically created via GitHub Actions when tags are pushed:

```bash
# Create a new release
git tag v1.0.0
git push origin v1.0.0
```

This will automatically:
- Build binaries for all supported platforms
- Create a GitHub release with the binaries
- Generate release notes
- Create checksums for verification

## Building

To build the tool from source:

```bash
cd franzgit
./build.sh
```

This will create:
- `franzgit` - Binary for current platform
- `dist/franzgit-linux-amd64` - Linux binary
- `dist/franzgit-darwin-amd64` - macOS Intel binary
- `dist/franzgit-darwin-arm64` - macOS Apple Silicon binary
- `dist/franzgit-windows-amd64.exe` - Windows binary

## Migration from Bash Scripts

This tool replaces the following bash scripts:
- `pull-all.sh` → `franzgit pull`
- `git-status.sh` → `franzgit status`
- `update-requirements.sh` → `franzgit update`

The Go tool provides the same functionality with better error handling, cross-platform support, and a more user-friendly interface.
