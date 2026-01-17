package main

import (
	"bufio"
	"embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

//go:embed templates/*.md
var embeddedTemplates embed.FS

var (
	verbose        bool
	guidelinesPath string
	dryRun         bool
)

var rootCmd = &cobra.Command{
	Use:   "francois",
	Short: "Agentic workflow tools for multi-repo development",
	Long:  "A CLI tool for managing Claude Code agent workflows across multiple repositories.",
}

var initCmd = &cobra.Command{
	Use:   "init [path]",
	Short: "Initialize AGENTS.md and CLAUDE.md files",
	Long:  "Initialize Claude Code agent files for the multirepo root and all subrepos.",
	Args:  cobra.MaximumNArgs(1),
	Run:   runInit,
}

var branchAgentCmd = &cobra.Command{
	Use:   "branch-agent <repo> [agentName]",
	Short: "Create agent branch in a new worktree",
	Long:  "Create a new agent branch and worktree beside the main repo. If no agentName provided, defaults to datetime stub.",
	Args:  cobra.MinimumNArgs(1),
	Run:   runBranchAgent,
}

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "Manage agents",
	Long:  "Commands for managing agent branches and worktrees.",
}

var agentsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all agent worktrees",
	Long:  "Show all agent worktrees across repositories.",
	Run:   runAgentsList,
}

var mergeAgentCmd = &cobra.Command{
	Use:   "merge-agent <worktree-name>",
	Short: "Merge agent branch and cleanup",
	Long:  "Merge agent branch into current branch of main worktree, then cleanup.",
	Args:  cobra.ExactArgs(1),
	Run:   runMergeAgent,
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")

	// init command flags
	homeDir, _ := os.UserHomeDir()
	defaultGuidelinesPath := filepath.Join(homeDir, ".franzgit", "agent-guidelines")
	initCmd.Flags().StringVar(&guidelinesPath, "guidelines-path", defaultGuidelinesPath, "Path to custom guidelines (overrides embedded templates)")
	initCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be created without making changes")
	rootCmd.AddCommand(initCmd)

	// agent commands
	rootCmd.AddCommand(branchAgentCmd)
	agentsCmd.AddCommand(agentsListCmd)
	rootCmd.AddCommand(agentsCmd)
	rootCmd.AddCommand(mergeAgentCmd)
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

func runCommand(cmd *exec.Cmd) (string, error) {
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

// FileStatus represents whether AGENTS.md and CLAUDE.md exist in a directory
type FileStatus struct {
	HasAgents bool
	HasClaude bool
}

// checkAgentFiles checks if AGENTS.md and CLAUDE.md exist in a directory
func checkAgentFiles(dirPath string) FileStatus {
	agentsPath := filepath.Join(dirPath, "AGENTS.md")
	claudePath := filepath.Join(dirPath, "CLAUDE.md")

	_, agentsErr := os.Stat(agentsPath)
	_, claudeErr := os.Stat(claudePath)

	return FileStatus{
		HasAgents: agentsErr == nil,
		HasClaude: claudeErr == nil,
	}
}

// askUserYesNo prompts the user for a yes/no answer
func askUserYesNo(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("%s [y/n]: ", prompt)
		input, err := reader.ReadString('\n')
		if err != nil {
			return false
		}
		input = strings.TrimSpace(strings.ToLower(input))
		switch input {
		case "y", "yes":
			return true
		case "n", "no":
			return false
		default:
			fmt.Println("Please enter 'y' or 'n'")
		}
	}
}

func runInit(cmd *cobra.Command, args []string) {
	rootDir, err := getRootDir(getArg(args, 0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	repoNames, err := getRepoNames(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("🔍 Found %d repositories in %s\n", len(repoNames), rootDir)

	// Check if claude CLI is available
	if _, err := exec.LookPath("claude"); err != nil {
		fmt.Fprintln(os.Stderr, "❌ Claude Code CLI not found. Please install it first:")
		fmt.Fprintln(os.Stderr, "   npm install -g @anthropic-ai/claude-code")
		os.Exit(1)
	}

	// Check existing files at root and in each repo
	rootStatus := checkAgentFiles(rootDir)
	repoStatuses := make(map[string]FileStatus)
	var reposNeedingCreate []string
	var reposWithExisting []string

	for _, repoName := range repoNames {
		repoPath := filepath.Join(rootDir, repoName)
		status := checkAgentFiles(repoPath)
		repoStatuses[repoName] = status

		if status.HasAgents || status.HasClaude {
			reposWithExisting = append(reposWithExisting, repoName)
		} else {
			reposNeedingCreate = append(reposNeedingCreate, repoName)
		}
	}

	// Summarize findings
	rootHasExisting := rootStatus.HasAgents || rootStatus.HasClaude

	if dryRun {
		fmt.Println("\n[DRY RUN] Analysis:")
		if rootHasExisting {
			fmt.Printf("  📁 Root: AGENTS.md=%v, CLAUDE.md=%v (existing)\n", rootStatus.HasAgents, rootStatus.HasClaude)
		} else {
			fmt.Printf("  📁 Root: Would create AGENTS.md and CLAUDE.md\n")
		}
		for _, repoName := range reposNeedingCreate {
			fmt.Printf("  📁 %s: Would create AGENTS.md and CLAUDE.md\n", repoName)
		}
		for _, repoName := range reposWithExisting {
			status := repoStatuses[repoName]
			fmt.Printf("  📁 %s: AGENTS.md=%v, CLAUDE.md=%v (existing)\n", repoName, status.HasAgents, status.HasClaude)
		}
		return
	}

	// Track whether we should review existing files
	reviewExisting := false

	// Report and ask about existing files
	if rootHasExisting || len(reposWithExisting) > 0 {
		fmt.Println("\n📋 Existing files detected:")
		if rootHasExisting {
			fmt.Printf("   Root: AGENTS.md=%v, CLAUDE.md=%v\n", rootStatus.HasAgents, rootStatus.HasClaude)
		}
		for _, repoName := range reposWithExisting {
			status := repoStatuses[repoName]
			fmt.Printf("   %s: AGENTS.md=%v, CLAUDE.md=%v\n", repoName, status.HasAgents, status.HasClaude)
		}
		fmt.Println()
		reviewExisting = askUserYesNo("Would you like to review and update existing files to align with current codebase and best practices?")
	}

	// Process root directory
	if rootHasExisting {
		if reviewExisting {
			fmt.Println("\n🤖 Spawning Claude agent to review multirepo root...")
			if err := reviewMultirepoWithAgent(rootDir, repoNames); err != nil {
				fmt.Fprintf(os.Stderr, "❌ Failed to review multirepo AGENTS.md: %v\n", err)
			} else {
				fmt.Println("   ✅ Reviewed and updated AGENTS.md and CLAUDE.md")
			}
		} else {
			fmt.Println("\n⏭️  Skipping existing root files")
		}
	} else {
		fmt.Println("\n🤖 Spawning Claude agent for multirepo root...")
		if err := initMultirepoWithAgent(rootDir, repoNames); err != nil {
			fmt.Fprintf(os.Stderr, "❌ Failed to create multirepo AGENTS.md: %v\n", err)
		} else {
			fmt.Println("   ✅ Created AGENTS.md and CLAUDE.md")
		}
	}

	// Process repos that need creation
	totalCount := len(reposNeedingCreate)
	if reviewExisting {
		totalCount += len(reposWithExisting)
	}
	currentIndex := 0

	for _, repoName := range reposNeedingCreate {
		currentIndex++
		repoPath := filepath.Join(rootDir, repoName)
		fmt.Printf("\n🤖 [%d/%d] Spawning Claude agent for %s (create)...\n", currentIndex, totalCount, repoName)

		if err := initSubrepoWithAgent(repoPath, repoName); err != nil {
			fmt.Fprintf(os.Stderr, "   ⚠️  Error: %v\n", err)
			continue
		}
		fmt.Printf("   ✅ Created AGENTS.md and CLAUDE.md\n")
	}

	// Process repos with existing files (if user opted to review)
	if reviewExisting {
		for _, repoName := range reposWithExisting {
			currentIndex++
			repoPath := filepath.Join(rootDir, repoName)
			fmt.Printf("\n🤖 [%d/%d] Spawning Claude agent for %s (review)...\n", currentIndex, totalCount, repoName)

			if err := reviewSubrepoWithAgent(repoPath, repoName); err != nil {
				fmt.Fprintf(os.Stderr, "   ⚠️  Error: %v\n", err)
				continue
			}
			fmt.Printf("   ✅ Reviewed and updated AGENTS.md and CLAUDE.md\n")
		}
	} else if len(reposWithExisting) > 0 {
		fmt.Printf("\n⏭️  Skipping %d repos with existing files\n", len(reposWithExisting))
	}

	fmt.Println("\n✅ Initialization complete!")
}

// getAllTemplates returns all available template content for the agent prompt
// It dynamically discovers all .md files from embedded templates and custom guidelines path
func getAllTemplates() string {
	var result strings.Builder
	seen := make(map[string]bool)

	// First, check custom guidelines path for overrides
	if entries, err := os.ReadDir(guidelinesPath); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			content, err := os.ReadFile(filepath.Join(guidelinesPath, entry.Name()))
			if err != nil {
				continue
			}
			if verbose {
				fmt.Printf("   [INFO] Loading custom template: %s\n", entry.Name())
			}
			result.WriteString(fmt.Sprintf("\n--- %s ---\n", entry.Name()))
			result.WriteString(string(content))
			result.WriteString("\n")
			seen[entry.Name()] = true
		}
	}

	// Then, add embedded templates that weren't overridden
	if entries, err := embeddedTemplates.ReadDir("templates"); err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			if seen[entry.Name()] {
				continue // Skip if custom version exists
			}
			content, err := embeddedTemplates.ReadFile("templates/" + entry.Name())
			if err != nil {
				continue
			}
			result.WriteString(fmt.Sprintf("\n--- %s ---\n", entry.Name()))
			result.WriteString(string(content))
			result.WriteString("\n")
		}
	}

	return result.String()
}

// getTemplate reads a specific template, preferring custom file over embedded
func getTemplate(name string) (string, error) {
	// First check for custom file in guidelines path
	customPath := filepath.Join(guidelinesPath, name)
	if content, err := os.ReadFile(customPath); err == nil {
		return string(content), nil
	}

	// Fall back to embedded template
	embeddedPath := "templates/" + name
	if content, err := embeddedTemplates.ReadFile(embeddedPath); err == nil {
		return string(content), nil
	}

	return "", fmt.Errorf("template not found: %s", name)
}

func initMultirepoWithAgent(rootDir string, repoNames []string) error {
	repoList := strings.Join(repoNames, ", ")
	guidelines, _ := getTemplate("MULTIREPO_GUIDELINES.md")
	prompt := BuildMultirepoInitPrompt(repoList, guidelines)
	return runClaudeAgent(rootDir, prompt)
}

func initSubrepoWithAgent(repoPath, repoName string) error {
	templates := getAllTemplates()
	prompt := BuildSubrepoInitPrompt(repoName, templates)
	return runClaudeAgent(repoPath, prompt)
}

func reviewMultirepoWithAgent(rootDir string, repoNames []string) error {
	repoList := strings.Join(repoNames, ", ")
	guidelines, _ := getTemplate("MULTIREPO_GUIDELINES.md")
	prompt := BuildMultirepoReviewPrompt(repoList, guidelines)
	return runClaudeAgent(rootDir, prompt)
}

func reviewSubrepoWithAgent(repoPath, repoName string) error {
	templates := getAllTemplates()
	prompt := BuildSubrepoReviewPrompt(repoName, templates)
	return runClaudeAgent(repoPath, prompt)
}

func runClaudeAgent(workDir, prompt string) error {
	// Run claude with the prompt - it will create files and may ask for permissions
	claudeCmd := exec.Command("claude", prompt)
	claudeCmd.Dir = workDir
	claudeCmd.Stdin = os.Stdin
	claudeCmd.Stdout = os.Stdout
	claudeCmd.Stderr = os.Stderr

	err := claudeCmd.Run()
	if err != nil {
		return fmt.Errorf("claude agent failed: %v", err)
	}

	return nil
}

func runBranchAgent(cmd *cobra.Command, args []string) {
	repoName := args[0]
	var agentName string
	if len(args) > 1 {
		agentName = args[1]
	}

	rootDir, err := getRootDir("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	repoPath := filepath.Join(rootDir, repoName)

	// Check if repo exists
	if !isGitRepo(repoPath) {
		fmt.Fprintf(os.Stderr, "❌ Repository not found: %s\n", repoName)
		os.Exit(1)
	}

	// Generate worktree name
	var worktreeName string
	if agentName != "" {
		worktreeName = fmt.Sprintf("%s-%s", repoName, agentName)
	} else {
		// Default to datetime stub: repo-agent-20250117-1523
		dateSuffix := time.Now().Format("20060102-1504")
		worktreeName = fmt.Sprintf("%s-agent-%s", repoName, dateSuffix)
	}

	worktreePath := filepath.Join(rootDir, worktreeName)
	branchName := worktreeName

	// Check if worktree already exists
	if _, err := os.Stat(worktreePath); err == nil {
		fmt.Fprintf(os.Stderr, "❌ Worktree already exists: %s\n", worktreePath)
		os.Exit(1)
	}

	if verbose {
		fmt.Printf("[INFO] Creating agent branch %s for %s\n", branchName, repoName)
	}

	// Create worktree with new branch
	gitCmd := exec.Command("git", "worktree", "add", worktreePath, "-b", branchName)
	gitCmd.Dir = repoPath

	output, err := gitCmd.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to create agent branch: %s\n", strings.TrimSpace(string(output)))
		os.Exit(1)
	}

	fmt.Printf("✅ Created agent branch: %s\n", branchName)
	fmt.Printf("   Worktree: %s\n", worktreePath)
	fmt.Printf("\n   To work in this branch:\n")
	fmt.Printf("   cd %s\n", worktreePath)
}

func runAgentsList(cmd *cobra.Command, args []string) {
	rootDir, err := getRootDir("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	repoNames, err := getRepoNames(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("📋 Agent Worktrees")
	fmt.Println()
	fmt.Printf("%-25s | %-40s | %s\n", "Repository", "Worktree Path", "Branch")
	fmt.Println(strings.Repeat("=", 90))

	foundWorktrees := false
	for _, repoName := range repoNames {
		repoPath := filepath.Join(rootDir, repoName)

		listCmd := exec.Command("git", "worktree", "list", "--porcelain")
		listCmd.Dir = repoPath

		output, err := runCommand(listCmd)
		if err != nil {
			continue
		}

		// Parse porcelain output
		lines := strings.Split(output, "\n")
		var currentWorktree, currentBranch string
		for _, line := range lines {
			if strings.HasPrefix(line, "worktree ") {
				currentWorktree = strings.TrimPrefix(line, "worktree ")
			} else if strings.HasPrefix(line, "branch ") {
				currentBranch = strings.TrimPrefix(line, "branch refs/heads/")
			} else if line == "" && currentWorktree != "" {
				// End of worktree entry
				// Only show agent worktrees (those with -agent- in the name)
				if strings.Contains(currentWorktree, "-agent-") || strings.Contains(currentBranch, "-agent-") {
					fmt.Printf("%-25s | %-40s | %s\n", repoName, currentWorktree, currentBranch)
					foundWorktrees = true
				}
				currentWorktree = ""
				currentBranch = ""
			}
		}
		// Handle last entry
		if currentWorktree != "" && (strings.Contains(currentWorktree, "-agent-") || strings.Contains(currentBranch, "-agent-")) {
			fmt.Printf("%-25s | %-40s | %s\n", repoName, currentWorktree, currentBranch)
			foundWorktrees = true
		}
	}

	if !foundWorktrees {
		fmt.Println("No agent worktrees found.")
	}
}

func runMergeAgent(cmd *cobra.Command, args []string) {
	worktreeName := args[0]

	rootDir, err := getRootDir("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to determine root directory: %v\n", err)
		os.Exit(1)
	}

	worktreePath := filepath.Join(rootDir, worktreeName)

	// Check if worktree exists
	if _, err := os.Stat(worktreePath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "❌ Worktree not found: %s\n", worktreePath)
		os.Exit(1)
	}

	// Find the main repo by parsing the worktree name (format: reponame-agent-date or reponame-customname)
	// We need to find which repo this worktree belongs to
	repoNames, err := getRepoNames(rootDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to scan repositories: %v\n", err)
		os.Exit(1)
	}

	var mainRepoName string
	for _, repoName := range repoNames {
		if strings.HasPrefix(worktreeName, repoName+"-") {
			mainRepoName = repoName
			break
		}
	}

	if mainRepoName == "" {
		fmt.Fprintf(os.Stderr, "❌ Could not determine main repository for worktree: %s\n", worktreeName)
		os.Exit(1)
	}

	mainRepoPath := filepath.Join(rootDir, mainRepoName)
	branchName := worktreeName // Branch name is same as worktree name

	fmt.Printf("🔄 Merging %s into current branch of %s...\n", branchName, mainRepoName)

	// Get current branch in main repo
	currentBranchCmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	currentBranchCmd.Dir = mainRepoPath
	currentBranch, err := runCommand(currentBranchCmd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to get current branch: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("   Target branch: %s\n", currentBranch)

	// Merge the agent branch
	mergeCmd := exec.Command("git", "merge", branchName, "-m", fmt.Sprintf("Merge agent branch '%s'", branchName))
	mergeCmd.Dir = mainRepoPath

	output, err := mergeCmd.CombinedOutput()
	if err != nil {
		fmt.Printf("❌ Merge failed. You may need to resolve conflicts manually.\n")
		fmt.Printf("   Output: %s\n", strings.TrimSpace(string(output)))
		fmt.Printf("\nAfter resolving conflicts, run:\n")
		fmt.Printf("   cd %s\n", mainRepoPath)
		fmt.Printf("   git add . && git commit\n")
		fmt.Printf("   francois merge-agent %s  # to cleanup\n", worktreeName)
		os.Exit(1)
	}

	fmt.Printf("✅ Merge successful\n")

	// Remove worktree
	fmt.Printf("🧹 Removing worktree...\n")
	removeCmd := exec.Command("git", "worktree", "remove", worktreePath)
	removeCmd.Dir = mainRepoPath

	if output, err := removeCmd.CombinedOutput(); err != nil {
		fmt.Printf("⚠️  Failed to remove worktree: %s\n", strings.TrimSpace(string(output)))
		fmt.Printf("   You may need to remove it manually: git worktree remove %s\n", worktreePath)
	} else {
		fmt.Printf("✅ Worktree removed\n")
	}

	// Delete the branch
	fmt.Printf("🧹 Deleting agent branch...\n")
	deleteBranchCmd := exec.Command("git", "branch", "-d", branchName)
	deleteBranchCmd.Dir = mainRepoPath

	if output, err := deleteBranchCmd.CombinedOutput(); err != nil {
		fmt.Printf("⚠️  Failed to delete branch: %s\n", strings.TrimSpace(string(output)))
		fmt.Printf("   You may need to delete it manually: git branch -d %s\n", branchName)
	} else {
		fmt.Printf("✅ Branch deleted\n")
	}

	fmt.Printf("\n✅ Agent branch '%s' merged and cleaned up successfully!\n", branchName)
}

func getArg(args []string, index int) string {
	if index < len(args) {
		return args[index]
	}
	return ""
}
