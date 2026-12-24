package pack_test

import (
	"path/filepath"
	"strings"
	"testing"

	"loom/internal/pack"
)

func TestLoadRepoPacksAndSkills(t *testing.T) {
	root := filepath.Join("..", "..")
	reg, err := pack.Load(filepath.Join(root, "packs"), filepath.Join(root, "skills"))
	if err != nil {
		t.Fatalf("pack.Load failed: %v", err)
	}
	wantPacks := []string{"software-engineering", "ui-ux-design", "research-writing", "market-research"}
	for _, id := range wantPacks {
		if _, ok := reg.Packs[id]; !ok {
			t.Fatalf("missing pack %q", id)
		}
	}
	if len(reg.Skills) < 10 {
		t.Fatalf("expected >= 10 skills, got %d", len(reg.Skills))
	}

	// Verify role-scoping: researcher must NOT get prod-backend.
	rSkills := reg.SkillsFor("research-writing", "researcher", "gather")
	for _, sk := range rSkills {
		if sk.ID == "prod-backend" {
			t.Fatalf("researcher unexpectedly received prod-backend skill")
		}
	}
	// Verify designer in ui-ux-design gets impeccable.
	dSkills := reg.SkillsFor("ui-ux-design", "designer", "variants")
	foundImpeccable := false
	for _, sk := range dSkills {
		if sk.ID == "impeccable" {
			foundImpeccable = true
		}
	}
	if !foundImpeccable {
		t.Fatalf("designer missing impeccable skill on variants stage")
	}

	// Verify cross-agent skill resolution for kiro, claude, and agy.
	imp := reg.Skills["impeccable"]
	if got := pack.ResolveSkillPath(root, "kiro", imp); !strings.Contains(got, ".kiro/skills/impeccable/SKILL.md") {
		t.Fatalf("kiro resolved unexpected path: %s", got)
	}
	if got := pack.ResolveSkillPath(root, "claude", imp); !strings.Contains(got, ".claude/skills/impeccable/SKILL.md") {
		t.Fatalf("claude resolved unexpected path: %s", got)
	}
	if got := pack.ResolveSkillPath(root, "agy", imp); !strings.Contains(got, ".agents/skills/impeccable/SKILL.md") {
		t.Fatalf("agy resolved unexpected path: %s", got)
	}
}
