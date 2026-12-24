package core_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"loom/internal/core"
	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
)

func TestDeleteProjectRemoveAndPurge(t *testing.T) {
	ctx := context.Background()
	ws := t.TempDir()
	projBase := filepath.Join(ws, "projects")

	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	root := filepath.Join("..", "..")
	reg, err := pack.Load(filepath.Join(root, "packs"), filepath.Join(root, "skills"))
	if err != nil {
		t.Fatalf("load packs: %v", err)
	}

	c := core.New(st, reg, &runner.FakeRunner{}, ws, filepath.Join(ws, "vault"), nil)
	c.SetProjectsDir(projBase)

	// Remove keeps folder on disk.
	p1, err := c.CreateProject(ctx, core.CreateProjectInput{
		Name:   "Alpha Keep",
		PackID: "ui-ux-design",
		Goal:   "Test remove",
	})
	if err != nil {
		t.Fatalf("CreateProject p1: %v", err)
	}
	// Wrong confirmation must fail.
	if _, err := c.DeleteProject(ctx, p1.ID, "wrong-name", false); err == nil {
		t.Fatalf("expected error on mismatched confirm_name")
	}
	if _, err := c.DeleteProject(ctx, p1.ID, "Alpha Keep", false); err != nil {
		t.Fatalf("remove p1 failed: %v", err)
	}
	if _, err := os.Stat(p1.DirPath); err != nil {
		t.Fatalf("expected folder %s to remain after remove: %v", p1.DirPath, err)
	}

	// Purge removes folder on disk too.
	p2, err := c.CreateProject(ctx, core.CreateProjectInput{
		Name:   "Beta Purge",
		PackID: "market-research",
		Goal:   "Test purge",
	})
	if err != nil {
		t.Fatalf("CreateProject p2: %v", err)
	}
	if _, err := c.DeleteProject(ctx, p2.ID, "Beta Purge", true); err != nil {
		t.Fatalf("purge p2 failed: %v", err)
	}
	if _, err := os.Stat(p2.DirPath); !os.IsNotExist(err) {
		t.Fatalf("expected folder %s to be deleted after purge", p2.DirPath)
	}
}
