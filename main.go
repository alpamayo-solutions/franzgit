package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

type RepoStatus struct {
	Name       string
	Branch     string
	Status     string
	Emoji      string
	HasChanges bool
	Behind     int
	Ahead      int
}

type RepoStats struct {
	Total    int
	UpToDate int
	Modified int
	Behind   int
	Ahead    int
	Diverged int
	Archived int
}

var (
	verbose bool
	rootDir string
)

var rootCmd = &cobra.Command{
	Use:   "franzgit",
	Short: "A comprehensive Git repository management tool",
	Long:  "A Go-based tool that provides git pull, status checking, and requirements update functionality across multiple repositories.",
}

var pullCmd = &cobra.Command{
	Use:   "pull [path]",
	Short: "Pull latest changes from all Git repositories",
	Long:  "Pulls the latest changes from all Git repositories in the specified directory or current directory.",
	Args:  cobra.MaximumNArgs(1),
	Run:   runPull,
}

var statusCmd = &cobra.Command{
	Use:   "status [path]",
	Short: "Check status of all Git repositories",
	Long:  "Shows the status of all Git repositories including branch, sync status, and local changes.",
	Args:  cobra.MaximumNArgs(1),
	Run:   runStatus,
}

var updateRequirementsCmd = &cobra.Command{
	Use:   "update-requirements [path]",
	Short: "Update requirements.txt in all repositories",
	Long:  "Commits and pushes changes to requirements.txt files in all repositories that have them in the specified directory or current directory.",
	Args:  cobra.MaximumNArgs(1),
	Run:   runUpdateRequirements,
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	rootCmd.AddCommand(pullCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(updateRequirementsCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func getRootDir(targetPath string) (string, error) {
	if targetPath != "" {
		absPath, err := filepath.Abs(targetPath)
		if err != nil {
			return "", fmt.Errorf("failed to get absolute path: %v", err)
		}
		return absPath, nil
	}

	// Default behavior: use current directory
	currentDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("failed to get current directory: %v", err)
	}

	return currentDir, nil
}

func isArchivedRepo(name string) bool {
	return strings.HasPrefix(name, "ARCHIVED_")
}

func isGitRepo(path string) bool {
	gitDir := filepath.Join(path, ".git")
	info, err := os.Stat(gitDir)
	return err == nil && info.IsDir()
}

func runCommand(cmd *exec.Cmd) (string, error) {
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func getCurrentBranch(repoPath string) (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = repoPath
	return runCommand(cmd)
}

func fetchRemote(repoPath string) error {
	cmd := exec.Command("git", "fetch", "--quiet", "origin")
	cmd.Dir = repoPath
	return cmd.Run()
}

func hasLocalChanges(repoPath string) (bool, error) {
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = repoPath
	output, err := runCommand(cmd)
	if err != nil {
		return false, err
	}
	return output != "", nil
}

func getCommitStatus(repoPath string) (behind, ahead int, err error) {
	cmd := exec.Command("git", "rev-list", "--count", "--left-right", "@{upstream}...HEAD")
	cmd.Dir = repoPath
	output, err := runCommand(cmd)
	if err != nil {
		return 0, 0, err
	}

	parts := strings.Fields(output)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("unexpected output format")
	}

	behind, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}

	ahead, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, err
	}

	return behind, ahead, nil
}

func determineStatus(hasChanges bool, behind, ahead int) (status, emoji string) {
	if hasChanges {
		return "MODIFIED", "🔶"
	}

	if behind > 0 && ahead > 0 {
		return "DIVERGED", "⚠️"
	}

	if behind > 0 {
		return "BEHIND", "⬇️"
	}

	if ahead > 0 {
		return "AHEAD", "⬆️"
	}

	return "UP-TO-DATE", "✅"
}

func scanRepositories(rootDir string) ([]RepoStatus, RepoStats, error) {
	var repos []RepoStatus
	var stats RepoStats

	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, stats, fmt.Errorf("failed to read directory: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		repoName := entry.Name()
		repoPath := filepath.Join(rootDir, repoName)

		if isArchivedRepo(repoName) {
			if verbose {
				fmt.Printf("[INFO] Skipping archived repository: %s\n", repoName)
			}
			stats.Archived++
			continue
		}

		if !isGitRepo(repoPath) {
			continue
		}

		stats.Total++

		if verbose {
			fmt.Printf("[INFO] Processing repository: %s\n", repoName)
		} else {
			fmt.Printf("\r🔄 Processing: %s%s", repoName, strings.Repeat(" ", 50))
		}

		branch, err := getCurrentBranch(repoPath)
		if err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to get branch for %s: %v\n", repoName, err)
			}
			continue
		}

		err = fetchRemote(repoPath)
		if err != nil && verbose {
			fmt.Printf("[WARN] Failed to fetch for %s: %v\n", repoName, err)
		}

		hasChanges, err := hasLocalChanges(repoPath)
		if err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to check local changes for %s: %v\n", repoName, err)
			}
			continue
		}

		behind, ahead, err := getCommitStatus(repoPath)
		if err != nil {
			// No upstream branch - this is not necessarily an error
			behind, ahead = 0, 0
		}

		status, emoji := determineStatus(hasChanges, behind, ahead)

		repo := RepoStatus{
			Name:       repoName,
			Branch:     branch,
			Status:     status,
			Emoji:      emoji,
			HasChanges: hasChanges,
			Behind:     behind,
			Ahead:      ahead,
		}

		repos = append(repos, repo)

		// Update stats
		switch status {
		case "UP-TO-DATE":
			stats.UpToDate++
		case "MODIFIED":
			stats.Modified++
		case "BEHIND":
			stats.Behind++
		case "AHEAD":
			stats.Ahead++
		case "DIVERGED":
			stats.Diverged++
		}
	}

	return repos, stats, nil
}

func runPull(cmd *cobra.Command, args []string) {
	var err error
	rootDir, err = getRootDir(getArg(args, 0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🔍 Scanning Git repositories...")

	repos, _, err := scanRepositories(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))

	successCount := 0
	failCount := 0

	for _, repo := range repos {
		if verbose {
			fmt.Printf("[INFO] Pulling latest changes for repository: %s\n", repo.Name)
		} else {
			fmt.Printf("\r🔄 Pulling: %s%s", repo.Name, strings.Repeat(" ", 50))
		}

		repoPath := filepath.Join(rootDir, repo.Name)
		pullCmd := exec.Command("git", "pull")
		pullCmd.Dir = repoPath

		if err := pullCmd.Run(); err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to pull for %s: %v\n", repo.Name, err)
			} else {
				fmt.Printf("\r❌ Failed to pull for %s\n", repo.Name)
			}
			failCount++
		} else {
			successCount++
		}
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))
	fmt.Printf("✅ Pulled %d repositories successfully", successCount)
	if failCount > 0 {
		fmt.Printf(", %d failed", failCount)
	}
	fmt.Println()
}

func runStatus(cmd *cobra.Command, args []string) {
	var err error
	rootDir, err = getRootDir(getArg(args, 0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🔍 Scanning Git repositories...")

	repos, stats, err := scanRepositories(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))

	// Print summary
	fmt.Println("📊 Git Repository Status Summary")
	fmt.Printf("   Found %d Git repositories\n", stats.Total)
	if stats.Archived > 0 {
		fmt.Printf("   Skipped %d archived repositories\n", stats.Archived)
	}
	fmt.Println()

	// Sort repositories by status priority
	sort.Slice(repos, func(i, j int) bool {
		priority := map[string]int{
			"MODIFIED":   0,
			"DIVERGED":   1,
			"BEHIND":     2,
			"AHEAD":      3,
			"UP-TO-DATE": 4,
		}
		return priority[repos[i].Status] < priority[repos[j].Status]
	})

	// Print table
	fmt.Printf("%-25s | %-25s | %s\n", "Repository", "Branch", "Status")
	fmt.Println(strings.Repeat("=", 65))

	for _, repo := range repos {
		fmt.Printf("%-25s | %-25s | %s %s\n", repo.Name, repo.Branch, repo.Emoji, repo.Status)
	}

	fmt.Println()
	fmt.Println("Status Legend:")
	fmt.Println("🔶 MODIFIED: Local changes not committed")
	fmt.Println("⚠️ DIVERGED: Local branch has diverged from remote")
	fmt.Println("⬇️ BEHIND:   Remote has commits that local doesn't have")
	fmt.Println("⬆️ AHEAD:    Local has commits that remote doesn't have")
	fmt.Println("✅ UP-TO-DATE: In sync with remote")
}

func runUpdateRequirements(cmd *cobra.Command, args []string) {
	var err error
	rootDir, err = getRootDir(getArg(args, 0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🔍 Scanning Git repositories...")

	repos, _, err := scanRepositories(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))

	successCount := 0
	skipCount := 0
	failCount := 0

	for _, repo := range repos {
		repoPath := filepath.Join(rootDir, repo.Name)
		requirementsPath := filepath.Join(repoPath, "requirements.txt")

		if _, err := os.Stat(requirementsPath); os.IsNotExist(err) {
			if verbose {
				fmt.Printf("[INFO] No requirements.txt found in %s\n", repo.Name)
			}
			skipCount++
			continue
		}

		if verbose {
			fmt.Printf("[INFO] Processing repository: %s\n", repo.Name)
		} else {
			fmt.Printf("\r🔄 Processing: %s%s", repo.Name, strings.Repeat(" ", 50))
		}

		// Add requirements.txt to git
		addCmd := exec.Command("git", "add", "requirements.txt")
		addCmd.Dir = repoPath
		if err := addCmd.Run(); err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to add requirements.txt for %s: %v\n", repo.Name, err)
			}
			failCount++
			continue
		}

		// Check if there are changes to commit
		diffCmd := exec.Command("git", "diff", "--cached", "--quiet")
		diffCmd.Dir = repoPath
		if err := diffCmd.Run(); err == nil {
			// No changes to commit
			if verbose {
				fmt.Printf("[INFO] No changes to commit in %s\n", repo.Name)
			}
			skipCount++
			continue
		}

		// Commit changes
		commitCmd := exec.Command("git", "commit", "-m", "update requirements.txt")
		commitCmd.Dir = repoPath
		if err := commitCmd.Run(); err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to commit for %s: %v\n", repo.Name, err)
			}
			failCount++
			continue
		}

		// Push changes
		pushCmd := exec.Command("git", "push")
		pushCmd.Dir = repoPath
		if err := pushCmd.Run(); err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to push for %s: %v\n", repo.Name, err)
			} else {
				fmt.Printf("\r❌ Failed to push for %s\n", repo.Name)
			}
			failCount++
		} else {
			successCount++
		}
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))
	fmt.Printf("✅ Updated %d repositories", successCount)
	if skipCount > 0 {
		fmt.Printf(", skipped %d (no changes)", skipCount)
	}
	if failCount > 0 {
		fmt.Printf(", %d failed", failCount)
	}
	fmt.Println()
}

func getArg(args []string, index int) string {
	if index < len(args) {
		return args[index]
	}
	return ""
}
