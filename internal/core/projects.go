package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"loom/internal/store"
	"loom/internal/vault"
)

var slugInvalidRe = regexp.MustCompile(`[^a-z0-9-]+`)

type CreateProjectInput struct {
	Name            string `json:"name"`
	PackID          string `json:"pack_id"`
	Description     string `json:"description"`
	Goal            string `json:"goal"`
	Autonomy        string `json:"autonomy"` // full | smart-intake | checkpoint-design
	AutoPlanBacklog *bool  `json:"auto_plan_backlog,omitempty"`
}

func slugify(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	s = slugInvalidRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

func DefaultProjectsDir() string {
	if env := os.Getenv("LOOM_PROJECTS_DIR"); env != "" {
		return env
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "loom-projects")
	}
	return filepath.Join(".", "projects")
}

// CreateProject initializes ~/loom-projects/<slug>/ with its own Obsidian vault and skill symlinks.
func (c *Core) CreateProject(ctx context.Context, in CreateProjectInput) (store.Project, error) {
	if strings.TrimSpace(in.Name) == "" {
		return store.Project{}, fmt.Errorf("project name is required")
	}
	if _, ok := c.Registry.Packs[in.PackID]; !ok {
		return store.Project{}, fmt.Errorf("unknown preset/pack %q", in.PackID)
	}
	slug := slugify(in.Name)
	if slug == "" {
		return store.Project{}, fmt.Errorf("invalid project name %q", in.Name)
	}
	baseDir := c.projectsDir
	if baseDir == "" {
		baseDir = DefaultProjectsDir()
	}
	dirPath := filepath.Join(baseDir, slug)
	vaultPath := filepath.Join(dirPath, "vault")

	subdirs := []string{
		filepath.Join(vaultPath, "00-inbox"),
		filepath.Join(vaultPath, "10-missions"),
		filepath.Join(vaultPath, "20-research"),
		filepath.Join(vaultPath, "30-design"),
		filepath.Join(vaultPath, "40-specs"),
		filepath.Join(vaultPath, "50-decisions"),
	}
	for _, sd := range subdirs {
		if err := os.MkdirAll(sd, 0o755); err != nil {
			return store.Project{}, fmt.Errorf("create project dir %s: %w", sd, err)
		}
	}

	// Link Loom's synced skill directories so kiro, claude, and agy see every skill inside the project.
	for _, rel := range []string{".kiro/skills", ".agents/skills", ".claude/skills"} {
		src := filepath.Join(c.defaultWorkspace, rel)
		dst := filepath.Join(dirPath, rel)
		if info, err := os.Stat(src); err == nil && info.IsDir() {
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err == nil {
				_ = os.Remove(dst)
				_ = os.Symlink(src, dst)
			}
		}
	}

	// Configure headless FigCraft MCP strictly inside vault/30-design for UI/UX and SWE projects.
	if usesFigCraft(in.PackID) {
		_ = EnsureProjectFigCraftMCP(dirPath, vaultPath)
	}

	id := c.nextID("PRJ")
	summary := strings.TrimSpace(in.Description)
	if summary == "" {
		summary = strings.TrimSpace(in.Goal)
	}
	if len(summary) > 155 {
		summary = summary[:152] + "..."
	}
	projNote := fmt.Sprintf(`---
id: %s
type: mission
status: active
summary: %q
tags: [%s, project]
---

# %s

**Preset:** %s

## Purpose
%s

## Goal
%s
`, id, summary, in.PackID, strings.TrimSpace(in.Name), in.PackID, strings.TrimSpace(in.Description), strings.TrimSpace(in.Goal))

	if err := os.WriteFile(filepath.Join(vaultPath, "10-missions", "PROJECT.md"), []byte(projNote), 0o644); err != nil {
		return store.Project{}, fmt.Errorf("write PROJECT.md: %w", err)
	}

	aut := strings.TrimSpace(in.Autonomy)
	if aut == "" {
		aut = "smart-intake"
	}
	proj := store.Project{
		ID:          id,
		Name:        strings.TrimSpace(in.Name),
		Slug:        slug,
		PackID:      in.PackID,
		Description: strings.TrimSpace(in.Description),
		Goal:        strings.TrimSpace(in.Goal),
		Autonomy:    aut,
		DirPath:     dirPath,
		VaultPath:   vaultPath,
	}
	c.EnsureProjectScaffold(proj)
	if err := c.Store.CreateProject(ctx, proj); err != nil {
		return store.Project{}, err
	}
	_, _ = vault.IndexVault(ctx, c.Store, vaultPath)
	c.emit(ctx, "", "", "", "project_created", map[string]any{"id": proj.ID, "name": proj.Name, "slug": proj.Slug, "pack_id": proj.PackID, "dir_path": proj.DirPath})

	// Launch either auto-planned backlog missions (default for full projects) or a single initial mission.
	initialGoal := strings.TrimSpace(in.Goal)
	if desc := strings.TrimSpace(in.Description); desc != "" && desc != initialGoal {
		if initialGoal != "" {
			initialGoal = desc + "\n\nGoal: " + initialGoal
		} else {
			initialGoal = desc
		}
	}
	autoPlan := in.AutoPlanBacklog == nil || *in.AutoPlanBacklog
	if initialGoal != "" {
		if autoPlan {
			projCopy := proj
			fallbackGoal := initialGoal
			go func() {
				bg := context.Background()
				c.emit(bg, "", "", "", "backlog_planning", map[string]any{"project_id": projCopy.ID, "name": projCopy.Name})
				items, err := c.PlanProjectBacklog(bg, projCopy.ID)
				if err == nil && len(items) > 0 {
					if _, lerr := c.LaunchBacklogMissions(bg, projCopy.ID); lerr == nil {
						return
					}
				}
				if err != nil {
					c.Logger.Warn("auto-plan backlog failed, falling back to single initial mission", "project", projCopy.ID, "err", err)
				}
				_, _ = c.CreateMission(bg, CreateMissionInput{
					ProjectID:     projCopy.ID,
					Title:         projCopy.Name + " (initial)",
					PackID:        projCopy.PackID,
					Goal:          fallbackGoal,
					Autonomy:      projCopy.Autonomy,
					WorkspacePath: projCopy.DirPath,
					VaultPath:     projCopy.VaultPath,
				})
			}()
		} else {
			_, _ = c.CreateMission(ctx, CreateMissionInput{
				ProjectID:     proj.ID,
				Title:         proj.Name + " (initial)",
				PackID:        proj.PackID,
				Goal:          initialGoal,
				Autonomy:      proj.Autonomy,
				WorkspacePath: proj.DirPath,
				VaultPath:     proj.VaultPath,
			})
		}
	}
	return c.Store.GetProject(ctx, proj.ID)
}

// DeleteProject removes a project from Loom. When purge is true, it also deletes its folder on disk
// strictly after verifying confirmName matches and the directory lives inside projectsDir.
func (c *Core) DeleteProject(ctx context.Context, id, confirmName string, purge bool) (store.Project, error) {
	proj, err := c.Store.GetProject(ctx, id)
	if err != nil {
		return store.Project{}, fmt.Errorf("project not found: %w", err)
	}
	if strings.TrimSpace(confirmName) != proj.Name {
		return store.Project{}, fmt.Errorf("confirmation name does not match project name %q", proj.Name)
	}
	if purge {
		baseDir := c.projectsDir
		if baseDir == "" {
			baseDir = DefaultProjectsDir()
		}
		absBase, err := filepath.Abs(baseDir)
		if err != nil {
			return store.Project{}, fmt.Errorf("resolve projects dir: %w", err)
		}
		absTarget, err := filepath.Abs(proj.DirPath)
		if err != nil {
			return store.Project{}, fmt.Errorf("resolve project dir: %w", err)
		}
		rel, err := filepath.Rel(absBase, absTarget)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			return store.Project{}, fmt.Errorf("refusing to purge path outside projects dir: %s", proj.DirPath)
		}
		if err := os.RemoveAll(absTarget); err != nil {
			return store.Project{}, fmt.Errorf("purge project files: %w", err)
		}
	}
	if err := c.Store.DeleteProject(ctx, proj.ID, proj.VaultPath); err != nil {
		return store.Project{}, err
	}
	mode := "remove"
	if purge {
		mode = "purge"
	}
	c.emit(ctx, "", "", "", "project_deleted", map[string]any{"id": proj.ID, "name": proj.Name, "mode": mode})
	return proj, nil
}
