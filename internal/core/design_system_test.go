package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"loom/internal/pack"
	"loom/internal/runner"
	"loom/internal/store"
)

func TestDesignSystemLockAndFeatureSkip(t *testing.T) {
	ctx := context.Background()
	ws := t.TempDir()
	vd := filepath.Join(ws, "vault")
	designDir := filepath.Join(vd, "30-design")
	_ = os.MkdirAll(designDir, 0o755)

	html := `<!doctype html><html><head>
<link href="https://fonts.googleapis.com/css2?family=Syne:wght@700&family=DM+Sans:wght@400;600&display=swap" rel="stylesheet">
<style>
:root {
  --bg: #0F1115;
  --surface: #171A21;
  --ink: #F3F4F6;
  --accent: #FF6B35;
}
</style></head><body>OK</body></html>`
	_ = os.WriteFile(filepath.Join(designDir, "MSN-1-polished.html"), []byte(html), 0o644)

	if !ExportDesignSystemFromHTML(vd, "MSN-1") {
		t.Fatal("expected ExportDesignSystemFromHTML to write DESIGN_SYSTEM.md")
	}
	if !HasDesignSystem(vd) {
		t.Fatal("expected HasDesignSystem to return true")
	}
	dsBytes, err := os.ReadFile(filepath.Join(designDir, "DESIGN_SYSTEM.md"))
	if err != nil {
		t.Fatalf("read DESIGN_SYSTEM.md: %v", err)
	}
	for _, want := range []string{"Syne", "--bg: #0F1115", "--accent: #FF6B35"} {
		if !strings.Contains(string(dsBytes), want) {
			t.Fatalf("DESIGN_SYSTEM.md missing %q", want)
		}
	}

	// Verify BL-002 automatically skips variants and human_pick when DESIGN_SYSTEM.md exists.
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	reg := &pack.Registry{
		Skills: map[string]*pack.Skill{},
		Packs: map[string]*pack.Pack{
			"ui-ux-design": {
				ID: "ui-ux-design", AutonomyDefault: "full",
				Roles: map[string]pack.Role{"designer": {Summary: "Design"}},
				Nodes: []pack.Node{
					{ID: "variants", Role: "designer", Kind: "agent"},
					{ID: "human_pick", Kind: "checkpoint", DependsOn: []string{"variants"}},
					{ID: "prototype", Role: "designer", Kind: "agent", DependsOn: []string{"human_pick"}},
				},
			},
		},
	}

	calls := 0
	fr := &runner.FakeRunner{
		Fn: func(_ context.Context, req runner.RunRequest) runner.RunResponse {
			calls++
			return runner.RunResponse{OK: true, CLISessionID: "s1", Output: "ok"}
		},
	}
	c := New(st, reg, fr, ws, vd, nil)
	m, err := c.CreateMission(ctx, CreateMissionInput{
		Title: "BL-002 — Home Screen", PackID: "ui-ux-design", Goal: "Design home", Autonomy: "full",
	})
	if err != nil {
		t.Fatalf("CreateMission: %v", err)
	}
	for i := 0; i < 3; i++ {
		if err := c.TickMission(ctx, m.ID); err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
	}
	if calls != 1 {
		t.Fatalf("expected only prototype to invoke runner (variants+human_pick skipped), got %d calls", calls)
	}
	tasks, _ := st.ListTasks(ctx, m.ID)
	for _, tk := range tasks {
		if (tk.NodeID == "variants" || tk.NodeID == "human_pick") && tk.Status != "skipped" {
			t.Fatalf("expected %s to be skipped, got %s", tk.NodeID, tk.Status)
		}
	}
}
