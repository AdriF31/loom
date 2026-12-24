package worktree

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Acquire creates an isolated git worktree for a parallel task under <repo>/.loom/worktrees/<name>.
func Acquire(ctx context.Context, repoDir, name string) (string, error) {
	safe := strings.ReplaceAll(strings.TrimSpace(name), "/", "-")
	if safe == "" || strings.Contains(safe, "..") {
		return "", fmt.Errorf("invalid worktree name %q", name)
	}
	wtPath := filepath.Join(repoDir, ".loom", "worktrees", safe)
	if _, err := os.Stat(wtPath); err == nil {
		return wtPath, nil
	}
	if err := os.MkdirAll(filepath.Dir(wtPath), 0o755); err != nil {
		return "", fmt.Errorf("mkdir worktrees dir: %w", err)
	}
	branch := "loom/" + safe
	cmd := exec.CommandContext(ctx, "git", "worktree", "add", "-B", branch, wtPath)
	cmd.Dir = repoDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("git worktree add %s: %w (%s)", safe, err, strings.TrimSpace(string(out)))
	}
	return wtPath, nil
}

// Release removes a previously created worktree cleanly.
func Release(ctx context.Context, repoDir, wtPath string) error {
	cmd := exec.CommandContext(ctx, "git", "worktree", "remove", "--force", wtPath)
	cmd.Dir = repoDir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git worktree remove %s: %w (%s)", wtPath, err, strings.TrimSpace(string(out)))
	}
	return nil
}
