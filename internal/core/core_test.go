package core_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"loom/internal/core"
	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
)

func TestMissionFlowGatesAndSessionResume(t *testing.T) {
	ctx := context.Background()
	ws := t.TempDir()
	vd := filepath.Join(ws, "vault")
	_ = os.MkdirAll(filepath.Join(vd, "30-design"), 0o755)

	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	reg := &pack.Registry{
		Skills: map[string]*pack.Skill{
			"caveman": {ID: "caveman", Stages: []string{"all"}, Source: "router", Path: "skills/caveman/SKILL.md"},
		},
		Packs: map[string]*pack.Pack{
			"test-pack": {
				ID:              "test-pack",
				AutonomyDefault: "checkpoint-design",
				Roles: map[string]pack.Role{
					"designer": {Summary: "Design", Skills: []string{"caveman"}},
				},
				Nodes: []pack.Node{
					{ID: "brief", Role: "designer", Kind: "agent", Writes: []string{"vault/30-design/brief.md"}, PostGates: []string{"file_exists", "frontmatter_valid"}},
					{ID: "pick", Kind: "checkpoint", DependsOn: []string{"brief"}, Prompt: "Pick variant"},
					{ID: "refine", Role: "designer", Kind: "agent", DependsOn: []string{"pick"}, Writes: []string{"vault/30-design/refine.md"}, PostGates: []string{"file_exists"}},
				},
			},
		},
	}

	var calls int
	var sawResume bool
	fr := &runner.FakeRunner{
		Fn: func(_ context.Context, req runner.RunRequest) runner.RunResponse {
			calls++
			if req.CLISessionID != "" {
				sawResume = true
			}
			var target string
			if strings.Contains(req.TaskID, "brief") {
				target = filepath.Join(vd, "30-design", "brief.md")
				_ = os.WriteFile(target, []byte("---\nid: BRIEF-1\ntype: brief\nsummary: \"Brief ready\"\n---\nBody\n"), 0o644)
			} else {
				target = filepath.Join(vd, "30-design", "refine.md")
				_ = os.WriteFile(target, []byte("refined"), 0o644)
			}
			sess := req.CLISessionID
			if sess == "" {
				sess = "sess-designer-1"
			}
			return runner.RunResponse{OK: true, CLISessionID: sess, Resumed: req.CLISessionID != "", Output: "done"}
		},
	}

	c := core.New(st, reg, fr, ws, vd, nil)
	m, err := c.CreateMission(ctx, core.CreateMissionInput{
		Title:  "Test Design",
		PackID: "test-pack",
		Goal:   "Build design brief",
	})
	if err != nil {
		t.Fatalf("CreateMission: %v", err)
	}

	// Tick 1: runs brief, passes post-gates (0 tokens).
	if err := c.TickMission(ctx, m.ID); err != nil {
		t.Fatalf("tick 1: %v", err)
	}
	// Tick 2: opens checkpoint (0 tokens).
	if err := c.TickMission(ctx, m.ID); err != nil {
		t.Fatalf("tick 2: %v", err)
	}
	escs, _ := st.ListEscalations(ctx, m.ID)
	if len(escs) != 1 || escs[0].Status != "open" {
		t.Fatalf("expected 1 open escalation, got %+v", escs)
	}
	if _, err := c.ResolveEscalation(ctx, escs[0].ID, "variant-a"); err != nil {
		t.Fatalf("ResolveEscalation: %v", err)
	}
	// Tick 3: runs refine with RESUMED session.
	if err := c.TickMission(ctx, m.ID); err != nil {
		t.Fatalf("tick 3: %v", err)
	}
	if calls != 2 || !sawResume {
		t.Fatalf("expected 2 CLI calls with resume on 2nd; calls=%d sawResume=%v", calls, sawResume)
	}
	got, _ := st.GetMission(ctx, m.ID)
	if got.Status != "done" {
		t.Fatalf("expected mission status done, got %s", got.Status)
	}
	stats, _ := st.ComputeEfficiency(ctx, m.ID)
	if stats.ResumedRuns != 1 || stats.RuleTransitions < 2 {
		t.Fatalf("unexpected efficiency stats: %+v", stats)
	}
}
