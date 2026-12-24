package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"loom/internal/runner"
	"loom/internal/store"
	"loom/internal/vault"
)

type BacklogItem struct {
	ID        string   `json:"id"`
	Priority  string   `json:"priority"`
	Title     string   `json:"title"`
	Goal      string   `json:"goal"`
	DependsOn []string `json:"depends_on,omitempty"`
}

var backlogRowRe = regexp.MustCompile(`^\|\s*(BL-\d+)\s*\|\s*(P[0-2])\s*\|\s*([^|]+?)\s*\|\s*([^|]+?)\s*\|(?:\s*([^|]*?)\s*\|)?`)
var blIDRe = regexp.MustCompile(`BL-\d+`)

// ParseBacklogItems deterministically extracts structured backlog items from BACKLOG.md (0 tokens).
func ParseBacklogItems(md string) []BacklogItem {
	items := []BacklogItem{}
	for _, line := range strings.Split(md, "\n") {
		m := backlogRowRe.FindStringSubmatch(strings.TrimSpace(line))
		if len(m) < 5 {
			continue
		}
		var deps []string
		if len(m) >= 6 && strings.TrimSpace(m[5]) != "" {
			deps = blIDRe.FindAllString(m[5], -1)
		}
		items = append(items, BacklogItem{
			ID:        strings.TrimSpace(m[1]),
			Priority:  strings.TrimSpace(m[2]),
			Title:     strings.TrimSpace(m[3]),
			Goal:      strings.TrimSpace(m[4]),
			DependsOn: deps,
		})
	}
	return items
}

// GetProjectBacklog reads BACKLOG.md and returns parsed items without calling any LLM.
func (c *Core) GetProjectBacklog(ctx context.Context, projectID string) ([]BacklogItem, bool, error) {
	proj, err := c.Store.GetProject(ctx, projectID)
	if err != nil {
		return nil, false, err
	}
	path := filepath.Join(proj.VaultPath, "40-specs", "BACKLOG.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []BacklogItem{}, false, nil
		}
		return nil, false, err
	}
	return ParseBacklogItems(string(raw)), true, nil
}

// PlanProjectBacklog executes one focused CLI run to turn the project's description & goal into
// BACKLOG.md, STRATEGY.md, and DEC-001.md (assumptions).
func (c *Core) PlanProjectBacklog(ctx context.Context, projectID string) ([]BacklogItem, error) {
	proj, err := c.Store.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	prompt := fmt.Sprintf(`You are the lead planner for project %q (preset: %s, autonomy: %s).
Description: %s
Main Goal: %s

Interpret the goal and produce 3 concise Obsidian files in one pass (do not ask follow-up questions; record sensible assumptions explicitly):

1. Write %s
   Must start with valid YAML frontmatter (id: BACKLOG, type: spec, mission: %s, status: approved, summary <= 160 chars, links: ["[[STRATEGY]]", "[[DEC-001]]"] — always quote wikilinks in YAML!).
   Include a markdown table with exact columns:
   | ID | Priority | Title | Goal | Depends On |
   | BL-001 | P0 | ... | ... | - |
   | BL-002 | P0 | ... | ... | BL-001 |
   Plan 3-6 small, crisp, ordered backlog items (P0 first). Use "-" when there is no dependency, or comma-separated BL-### IDs.

2. Write %s
   Valid YAML frontmatter with quoted links: ["[[BACKLOG]]", "[[DEC-001]]"].
   Execution strategy: recommended order, which items run in parallel, key risks, and MVP cutline.

3. Write %s
   Valid YAML frontmatter with quoted links: ["[[BACKLOG]]", "[[STRATEGY]]"].
   Record every assumption made without asking the user, labeled ASSUMPTION.
`,
		proj.Name, proj.PackID, proj.Autonomy, proj.Description, proj.Goal,
		filepath.Join(proj.VaultPath, "40-specs", "BACKLOG.md"), proj.ID,
		filepath.Join(proj.VaultPath, "40-specs", "STRATEGY.md"),
		filepath.Join(proj.VaultPath, "50-decisions", "DEC-001.md"),
	)

	activeRunner := c.GetRunner()
	resp := activeRunner.Run(ctx, runner.RunRequest{
		MissionID: proj.ID,
		TaskID:    proj.ID + ":plan-backlog",
		Role:      "planner",
		ModelTier: "deep",
		WorkDir:   proj.DirPath,
		Packet:    prompt,
	})
	if !resp.OK {
		return nil, fmt.Errorf("backlog planner failed: %s", resp.Err)
	}
	_, _ = vault.IndexVault(ctx, c.Store, proj.VaultPath)
	items, _, err := c.GetProjectBacklog(ctx, projectID)
	if err != nil {
		return nil, err
	}
	c.emit(ctx, "", "", "", "backlog_planned", map[string]any{"project_id": proj.ID, "count": len(items)})
	return items, nil
}

// LaunchBacklogMissions creates Missions inside the project for each parsed BL-### item not yet created (0 tokens).
func (c *Core) LaunchBacklogMissions(ctx context.Context, projectID string) ([]store.Mission, error) {
	proj, err := c.Store.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}
	items, exists, err := c.GetProjectBacklog(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !exists || len(items) == 0 {
		return nil, fmt.Errorf("no backlog items found in vault/40-specs/BACKLOG.md")
	}
	existing, _ := c.Store.ListMissions(ctx)
	seenTitles := make(map[string]bool)
	for _, m := range existing {
		if m.ProjectID == projectID {
			seenTitles[m.Title] = true
		}
	}
	created := []store.Mission{}
	for _, it := range items {
		title := fmt.Sprintf("%s — %s", it.ID, it.Title)
		if seenTitles[title] {
			continue
		}
		m, err := c.CreateMission(ctx, CreateMissionInput{
			ProjectID:     proj.ID,
			Title:         title,
			PackID:        proj.PackID,
			Goal:          it.Goal,
			Autonomy:      proj.Autonomy,
			WorkspacePath: proj.DirPath,
			VaultPath:     proj.VaultPath,
		})
		if err != nil {
			continue
		}
		created = append(created, m)
	}
	return created, nil
}
