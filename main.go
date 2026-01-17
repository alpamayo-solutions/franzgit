package main

import (
	"encoding/json"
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
	verbose       bool
	rootDir       string
	azureOrg      string
	azureProject  string
	createBranch  bool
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

var checkPRsCmd = &cobra.Command{
	Use:   "check-prs <target-branch>",
	Short: "List Azure DevOps PRs targeting a branch",
	Args:  cobra.ExactArgs(1),
	Run:   runCheckPRs,
}

var cloneDevOpsProjectCmd = &cobra.Command{
	Use:   "clone-devops-project <path>",
	Short: "Clone all repos in an Azure DevOps project",
	Args:  cobra.ExactArgs(1),
	Run:   runCloneDevOpsProject,
}

var checkoutCmd = &cobra.Command{
	Use:   "checkout <branch> [repo1 repo2 ...]",
	Short: "Checkout branch across multiple repositories",
	Long:  "Checkout a branch across all or specified repositories. Use -b to create a new branch.",
	Args:  cobra.MinimumNArgs(1),
	Run:   runCheckout,
}

var stashCmd = &cobra.Command{
	Use:   "stash [repo1 repo2 ...]",
	Short: "Stash changes across repositories",
	Long:  "Stash uncommitted changes in all or specified repositories.",
	Run:   runStash,
}

var unstashCmd = &cobra.Command{
	Use:   "unstash [repo1 repo2 ...]",
	Short: "Pop stash across repositories",
	Long:  "Pop stashed changes in all or specified repositories.",
	Run:   runUnstash,
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	rootCmd.AddCommand(pullCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(updateRequirementsCmd)
	checkPRsCmd.Flags().StringVar(&azureOrg, "org", "alpamayo-solutions", "Azure DevOps organization")
	checkPRsCmd.Flags().StringVar(&azureProject, "project", "composable-edge-node", "Azure DevOps project")
	rootCmd.AddCommand(checkPRsCmd)
	cloneDevOpsProjectCmd.Flags().StringVar(&azureOrg, "org", "alpamayo-solutions", "Azure DevOps organization")
	cloneDevOpsProjectCmd.Flags().StringVar(&azureProject, "project", "composable-edge-node", "Azure DevOps project")
	rootCmd.AddCommand(cloneDevOpsProjectCmd)
	checkoutCmd.Flags().BoolVarP(&createBranch, "branch", "b", false, "Create a new branch")
	rootCmd.AddCommand(checkoutCmd)
	rootCmd.AddCommand(stashCmd)
	rootCmd.AddCommand(unstashCmd)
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

func runCheckPRs(cmd *cobra.Command, args []string) {
	targetBranch := args[0]
	orgURL := fmt.Sprintf("https://dev.azure.com/%s", azureOrg)

	if verbose {
		fmt.Println("[INFO] Checking Azure CLI login status")
	}
	accountCmd := exec.Command("az", "account", "show")
	if err := accountCmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "You are not logged in to Azure CLI. Please run 'az login' first.")
		os.Exit(1)
	}

	reposHelp := exec.Command("az", "repos", "--help")
	if err := reposHelp.Run(); err != nil {
		installExt := exec.Command("az", "extension", "add", "--name", "azure-devops")
		if err := installExt.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "Failed to install Azure DevOps extension. Install with 'az extension add --name azure-devops'")
			os.Exit(1)
		}
	}

	if verbose {
		fmt.Printf("[INFO] Retrieving repositories in %s/%s...\n", azureOrg, azureProject)
	} else {
		fmt.Printf("🔍 Scanning repositories for PRs targeting '%s'...\n", targetBranch)
	}

	listCmd := exec.Command("az", "repos", "list", "--org", orgURL, "--project", azureProject, "-o", "json")
	reposJSON, err := listCmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "❌ Failed to list repositories")
		os.Exit(1)
	}

	type repoItem struct {
		Name string `json:"name"`
		ID   string `json:"id"`
	}
	var reposList []repoItem
	if err := json.Unmarshal(reposJSON, &reposList); err != nil {
		fmt.Fprintln(os.Stderr, "❌ Failed to parse repositories JSON")
		os.Exit(1)
	}

	type prItem struct {
		PullRequestID int    `json:"pullRequestId"`
		Title         string `json:"title"`
		SourceRefName string `json:"sourceRefName"`
		CreatedBy     struct {
			DisplayName string `json:"displayName"`
		} `json:"createdBy"`
		Status      string `json:"status"`
		MergeStatus string `json:"mergeStatus"`
	}

	var allPRs [][]string
	var mergeableCount int
	var conflictedCount int
	var otherCount int
	activeRepos := 0

	for i, r := range reposList {
		if strings.HasPrefix(r.Name, "ARCHIVED_") {
			if verbose {
				fmt.Printf("[INFO] Skipping archived repository: %s\n", r.Name)
			}
			continue
		}
		activeRepos++
		if verbose {
			fmt.Printf("[INFO] Checking repository: %s\n", r.Name)
		} else {
			fmt.Printf("\r🔄 Processing (%d/%d): %s", i+1, len(reposList), r.Name)
		}

		prCmd := exec.Command(
			"az", "repos", "pr", "list",
			"--org", orgURL,
			"--project", azureProject,
			"--repository", r.ID,
			"--target-branch", fmt.Sprintf("refs/heads/%s", targetBranch),
			"--status", "active",
			"-o", "json",
		)
		prsJSON, _ := prCmd.Output()
		var prs []prItem
		if len(prsJSON) == 0 {
			continue
		}
		if err := json.Unmarshal(prsJSON, &prs); err != nil {
			continue
		}
		if len(prs) == 0 {
			continue
		}
		for _, p := range prs {
			prID := strconv.Itoa(p.PullRequestID)
			src := strings.ReplaceAll(p.SourceRefName, "refs/heads/", "")
			statusText := "⏳ Unknown"
			if strings.Contains(strings.ToLower(p.MergeStatus), "conflict") {
				statusText = "❌ Conflicts"
				conflictedCount++
			} else if p.MergeStatus == "succeeded" {
				statusText = "✅ Ready"
				mergeableCount++
			} else if p.MergeStatus != "" {
				statusText = "⏳ " + p.MergeStatus
				otherCount++
			} else {
				otherCount++
			}
			allPRs = append(allPRs, []string{r.Name, prID, p.Title, src, statusText})
		}
	}

	if !verbose {
		fmt.Printf("\r%s\r", strings.Repeat(" ", 100))
	}

	fmt.Printf("📊 PR Summary for target branch '%s':\n", targetBranch)
	fmt.Printf("   Found %d open PRs across %d active repositories\n", len(allPRs), activeRepos)
	fmt.Println()
	if len(allPRs) > 0 {
		fmt.Printf("%-25s | %-5s | %-50s | %-30s | %s\n", "Repository", "PR #", "Title", "Source Branch", "Status")
		fmt.Println(strings.Repeat("=", 130))
		for _, row := range allPRs {
			title := row[2]
			if len(title) > 50 {
				title = title[:47] + "..."
			}
			fmt.Printf("%-25s | %-5s | %-50s | %-30s | %s\n", row[0], row[1], title, row[3], row[4])
		}
		fmt.Println()
		fmt.Printf("✅ Ready to merge: %d\n", mergeableCount)
		fmt.Printf("⚠️ Has conflicts: %d\n", conflictedCount)
		fmt.Printf("⏳ Other status: %d\n", otherCount)
		fmt.Println()
	} else {
		fmt.Printf("ℹ️ No open PRs found targeting '%s'\n", targetBranch)
	}
}

func runCloneDevOpsProject(cmd *cobra.Command, args []string) {
	newFolder := args[0]
	if _, err := os.Stat(newFolder); err == nil {
		fmt.Printf("❌ Directory '%s' already exists. Aborting.\n", newFolder)
		os.Exit(1)
	}
	if err := os.MkdirAll(newFolder, 0o755); err != nil {
		fmt.Printf("❌ Failed to create directory '%s'\n", newFolder)
		os.Exit(1)
	}

	if verbose {
		fmt.Printf("[INFO] Retrieving repositories in %s/%s...\n", azureOrg, azureProject)
	} else {
		fmt.Println("🔍 Scanning repositories...")
	}

	orgURL := fmt.Sprintf("https://dev.azure.com/%s", azureOrg)
	listCmd := exec.Command("az", "repos", "list", "--org", orgURL, "--project", azureProject, "-o", "json")
	reposJSON, err := listCmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "❌ Failed to list repositories")
		os.Exit(1)
	}
	type repoItem2 struct {
		Name string `json:"name"`
	}
	var repos []repoItem2
	if err := json.Unmarshal(reposJSON, &repos); err != nil {
		fmt.Fprintln(os.Stderr, "❌ Failed to parse repositories JSON")
		os.Exit(1)
	}

	for i, r := range repos {
		if strings.HasPrefix(r.Name, "ARCHIVED_") {
			if verbose {
				fmt.Printf("[INFO] Skipping archived repository: %s\n", r.Name)
			}
			continue
		}
		if verbose {
			fmt.Printf("[INFO] Cloning repository: %s\n", r.Name)
		} else {
			fmt.Printf("\r🔄 Cloning: %s", r.Name)
			if i == len(repos)-1 {
				fmt.Println()
			}
		}
		repoURL := fmt.Sprintf("git@ssh.dev.azure.com:v3/%s/%s/%s", azureOrg, azureProject, r.Name)
		cloneCmd := exec.Command("git", "clone", repoURL, filepath.Join(newFolder, r.Name))
		if err := cloneCmd.Run(); err != nil {
			fmt.Printf("\r❌ Failed to clone %s\n", r.Name)
			continue
		}
	}
	fmt.Println("✅ All repositories processed.")
}

// getRepoNames returns a list of repository names from the rootDir
func getRepoNames(rootDir string) ([]string, error) {
	var repoNames []string
	entries, err := os.ReadDir(rootDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %v", err)
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		repoName := entry.Name()
		repoPath := filepath.Join(rootDir, repoName)

		if isArchivedRepo(repoName) {
			continue
		}
		if !isGitRepo(repoPath) {
			continue
		}
		repoNames = append(repoNames, repoName)
	}
	return repoNames, nil
}

// filterRepos returns repos that match the specified names, or all repos if no names specified
func filterRepos(allRepos []string, specifiedRepos []string) []string {
	if len(specifiedRepos) == 0 {
		return allRepos
	}

	specifiedSet := make(map[string]bool)
	for _, r := range specifiedRepos {
		specifiedSet[r] = true
	}

	var result []string
	for _, r := range allRepos {
		if specifiedSet[r] {
			result = append(result, r)
		}
	}
	return result
}

// branchExists checks if a branch exists in the repo
func branchExists(repoPath, branchName string) bool {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", fmt.Sprintf("refs/heads/%s", branchName))
	cmd.Dir = repoPath
	return cmd.Run() == nil
}

func runCheckout(cmd *cobra.Command, args []string) {
	branchName := args[0]
	specifiedRepos := args[1:]

	var err error
	rootDir, err = getRootDir("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	allRepos, err := getRepoNames(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	targetRepos := filterRepos(allRepos, specifiedRepos)
	if len(targetRepos) == 0 {
		fmt.Fprintln(os.Stderr, "❌ No matching repositories found")
		os.Exit(1)
	}

	// Pre-flight check: ensure no repos have uncommitted changes
	fmt.Println("🔍 Checking for uncommitted changes...")
	var dirtyRepos []string
	for _, repoName := range targetRepos {
		repoPath := filepath.Join(rootDir, repoName)
		hasChanges, err := hasLocalChanges(repoPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to check status for %s: %v\n", repoName, err)
			os.Exit(1)
		}
		if hasChanges {
			dirtyRepos = append(dirtyRepos, repoName)
		}
	}

	if len(dirtyRepos) > 0 {
		fmt.Fprintln(os.Stderr, "❌ Cannot checkout: the following repositories have uncommitted changes:")
		for _, r := range dirtyRepos {
			fmt.Fprintf(os.Stderr, "   - %s\n", r)
		}
		fmt.Fprintln(os.Stderr, "\nPlease commit or stash your changes first. You can use 'franzgit stash' to stash all changes.")
		os.Exit(1)
	}

	// Perform checkout
	successCount := 0
	skipCount := 0
	failCount := 0

	for _, repoName := range targetRepos {
		repoPath := filepath.Join(rootDir, repoName)

		if verbose {
			fmt.Printf("[INFO] Checking out %s in %s\n", branchName, repoName)
		} else {
			fmt.Printf("\r🔄 Checkout: %s%s", repoName, strings.Repeat(" ", 50))
		}

		var gitCmd *exec.Cmd
		if createBranch {
			// Check if branch already exists
			if branchExists(repoPath, branchName) {
				fmt.Printf("\r⚠️  Branch '%s' already exists in %s, checking out existing branch\n", branchName, repoName)
				gitCmd = exec.Command("git", "checkout", branchName)
				skipCount++
			} else {
				gitCmd = exec.Command("git", "checkout", "-b", branchName)
			}
		} else {
			gitCmd = exec.Command("git", "checkout", branchName)
		}
		gitCmd.Dir = repoPath

		output, err := gitCmd.CombinedOutput()
		if err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to checkout in %s: %v\n%s\n", repoName, err, string(output))
			} else {
				fmt.Printf("\r❌ Failed to checkout in %s: %s\n", repoName, strings.TrimSpace(string(output)))
			}
			failCount++
		} else {
			successCount++
		}
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))
	fmt.Printf("✅ Checked out '%s' in %d repositories", branchName, successCount)
	if skipCount > 0 {
		fmt.Printf(", %d already had branch", skipCount)
	}
	if failCount > 0 {
		fmt.Printf(", %d failed", failCount)
	}
	fmt.Println()
}

func runStash(cmd *cobra.Command, args []string) {
	specifiedRepos := args

	var err error
	rootDir, err = getRootDir("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	allRepos, err := getRepoNames(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	targetRepos := filterRepos(allRepos, specifiedRepos)
	if len(targetRepos) == 0 {
		fmt.Fprintln(os.Stderr, "❌ No matching repositories found")
		os.Exit(1)
	}

	stashedCount := 0
	skipCount := 0
	failCount := 0

	for _, repoName := range targetRepos {
		repoPath := filepath.Join(rootDir, repoName)

		// Check if there are changes to stash
		hasChanges, err := hasLocalChanges(repoPath)
		if err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to check status for %s: %v\n", repoName, err)
			}
			failCount++
			continue
		}

		if !hasChanges {
			if verbose {
				fmt.Printf("[INFO] No changes to stash in %s\n", repoName)
			}
			skipCount++
			continue
		}

		if verbose {
			fmt.Printf("[INFO] Stashing changes in %s\n", repoName)
		} else {
			fmt.Printf("\r🔄 Stashing: %s%s", repoName, strings.Repeat(" ", 50))
		}

		stashCmd := exec.Command("git", "stash", "push", "-m", "franzgit stash")
		stashCmd.Dir = repoPath

		if err := stashCmd.Run(); err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to stash in %s: %v\n", repoName, err)
			} else {
				fmt.Printf("\r❌ Failed to stash in %s\n", repoName)
			}
			failCount++
		} else {
			stashedCount++
		}
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))
	fmt.Printf("✅ Stashed changes in %d repositories", stashedCount)
	if skipCount > 0 {
		fmt.Printf(", %d had no changes", skipCount)
	}
	if failCount > 0 {
		fmt.Printf(", %d failed", failCount)
	}
	fmt.Println()
}

func runUnstash(cmd *cobra.Command, args []string) {
	specifiedRepos := args

	var err error
	rootDir, err = getRootDir("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	allRepos, err := getRepoNames(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	targetRepos := filterRepos(allRepos, specifiedRepos)
	if len(targetRepos) == 0 {
		fmt.Fprintln(os.Stderr, "❌ No matching repositories found")
		os.Exit(1)
	}

	unstashedCount := 0
	skipCount := 0
	failCount := 0

	for _, repoName := range targetRepos {
		repoPath := filepath.Join(rootDir, repoName)

		// Check if there's a stash to pop
		listCmd := exec.Command("git", "stash", "list")
		listCmd.Dir = repoPath
		output, err := runCommand(listCmd)
		if err != nil || output == "" {
			if verbose {
				fmt.Printf("[INFO] No stash to pop in %s\n", repoName)
			}
			skipCount++
			continue
		}

		if verbose {
			fmt.Printf("[INFO] Popping stash in %s\n", repoName)
		} else {
			fmt.Printf("\r🔄 Unstashing: %s%s", repoName, strings.Repeat(" ", 50))
		}

		popCmd := exec.Command("git", "stash", "pop")
		popCmd.Dir = repoPath

		if err := popCmd.Run(); err != nil {
			if verbose {
				fmt.Printf("[ERROR] Failed to pop stash in %s: %v\n", repoName, err)
			} else {
				fmt.Printf("\r❌ Failed to pop stash in %s\n", repoName)
			}
			failCount++
		} else {
			unstashedCount++
		}
	}

	fmt.Printf("\r%s\r", strings.Repeat(" ", 100))
	fmt.Printf("✅ Popped stash in %d repositories", unstashedCount)
	if skipCount > 0 {
		fmt.Printf(", %d had no stash", skipCount)
	}
	if failCount > 0 {
		fmt.Printf(", %d failed", failCount)
	}
	fmt.Println()
}
