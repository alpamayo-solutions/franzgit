## Multi-Repository Development Guidelines

### Cross-Repo Changes

When making changes that span multiple repositories:

1. **Plan the dependency order** - Identify which repos depend on others and make changes in the correct sequence
2. **Use consistent branch names** - Create branches with the same name across related repos for easier tracking
3. **Coordinate commits** - Related changes should reference each other in commit messages

### Branch Naming Convention

- Feature branches: `feature/<description>`
- Bug fixes: `fix/<description>`
- Agent work branches: `<repo>-agent-<date>` (created automatically by `francois worktree`)

### Before Committing

- Ensure changes in one repo don't break dependent repos
- Run tests in all affected repositories
- Update any shared configuration or environment variables consistently

### Agent Workflow

When using Claude Code across this multi-repo project:

1. Use `francois worktree add <repo>` to create isolated workspaces for agent changes
2. Review agent changes in the worktree before merging
3. Use `francois merge-agent <worktree>` to merge and cleanup when satisfied
