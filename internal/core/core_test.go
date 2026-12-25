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

func TestFullAutoAutoPickDirection(t *testing.T) {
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
		Skills: map[string]*pack.Skill{},
		Packs: map[string]*pack.Pack{
			"ui-test": {
				ID: "ui-test", AutonomyDefault: "checkpoint-design",
				Roles: map[string]pack.Role{"designer": {Summary: "Design"}},
				Nodes: []pack.Node{
					{ID: "brief", Role: "designer", Kind: "agent", Writes: []string{"vault/30-design/{{mission}}-brief.md"}, PostGates: []string{"file_exists"}},
					{ID: "variants", Role: "designer", Kind: "agent", Writes: []string{"vault/30-design/{{mission}}-variants"}, PostGates: []string{"min_variants:2", "distinct_variants:2"}},
					{ID: "human_pick", Kind: "checkpoint", DependsOn: []string{"variants"}},
					{ID: "refine", Role: "designer", Kind: "agent", DependsOn: []string{"human_pick"}, Reads: []string{"vault/30-design/{{mission}}-brief.md"}, PostGates: []string{"file_exists"}},
				},
			},
		},
	}

	var refinePacket string
	fr := &runner.FakeRunner{
		Fn: func(_ context.Context, req runner.RunRequest) runner.RunResponse {
			switch {
			case strings.Contains(req.TaskID, ":brief"):
				brief := "---\nid: B1\ntype: brief\nsummary: \"Brief\"\n---\nSurface Mode: Operate\n\n## Style Dials\n- energy: calm\n- density: comfortable\n"
				_ = os.WriteFile(filepath.Join(vd, "30-design", req.MissionID+"-brief.md"), []byte(brief), 0o644)
			case strings.Contains(req.TaskID, ":variants"):
				dir := filepath.Join(vd, "30-design", req.MissionID+"-variants")
				_ = os.MkdirAll(dir, 0o755)
				_ = os.WriteFile(filepath.Join(dir, "variant-a.html"), []byte("<div><section><style>display:grid;grid-template-columns:1fr 1fr</style></div>"), 0o644)
				_ = os.WriteFile(filepath.Join(dir, "variant-b.html"), []byte("<div><section><article><style>display:flex;flex-direction:column</style></div>"), 0o644)
			default:
				refinePacket = req.Packet
				_ = os.WriteFile(filepath.Join(vd, "30-design", req.MissionID+"-prototype.html"), []byte("<html></html>"), 0o644)
			}
			return runner.RunResponse{OK: true, CLISessionID: "sess-1", Output: "ok"}
		},
	}

	c := core.New(st, reg, fr, ws, vd, nil)
	m, err := c.CreateMission(ctx, core.CreateMissionInput{
		Title: "Auto Pick", PackID: "ui-test", Goal: "Test", Autonomy: "full",
	})
	if err != nil {
		t.Fatalf("CreateMission: %v", err)
	}
	for i := 1; i <= 4; i++ {
		if err := c.TickMission(ctx, m.ID); err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
	}
	escs, _ := st.ListEscalations(ctx, m.ID)
	if len(escs) != 1 || escs[0].Status != "resolved" || !strings.Contains(escs[0].Resolution, "picked=variant-a.html") {
		t.Fatalf("expected auto-picked resolved escalation, got %+v", escs)
	}
	if !strings.Contains(escs[0].Resolution, "energy: calm") {
		t.Fatalf("expected brief Style Dials in pick resolution, got %q", escs[0].Resolution)
	}
	for _, want := range []string{"## Approved Direction & Style Dials", "picked=variant-a.html", "## Committed Visual World (from Brief)", "Surface mode: Operate"} {
		if !strings.Contains(refinePacket, want) {
			t.Fatalf("refine packet missing %q", want)
		}
	}
}

func TestAutoPickPrefersCleanCraftVariantAndEscalatesTerminalFailure(t *testing.T) {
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
		Skills: map[string]*pack.Skill{},
		Packs: map[string]*pack.Pack{
			"ui-pick": {
				ID: "ui-pick", AutonomyDefault: "full",
				Roles: map[string]pack.Role{"designer": {Summary: "Design"}},
				Nodes: []pack.Node{
					{ID: "variants", Role: "designer", Kind: "agent", Writes: []string{"vault/30-design/{{mission}}-variants"}, PostGates: []string{"min_variants:2"}},
					{ID: "human_pick", Kind: "checkpoint", DependsOn: []string{"variants"}},
					{ID: "prototype", Role: "designer", Kind: "agent", DependsOn: []string{"human_pick"}, Writes: []string{"vault/30-design/{{mission}}-prototype.html"}, PostGates: []string{"file_exists"}},
				},
			},
		},
	}

	fr := &runner.FakeRunner{
		Fn: func(_ context.Context, req runner.RunRequest) runner.RunResponse {
			if strings.Contains(req.TaskID, ":variants") {
				dir := filepath.Join(vd, "30-design", req.MissionID+"-variants")
				_ = os.MkdirAll(dir, 0o755)
				// Alphabetically first, but slop HTML.
				_ = os.WriteFile(filepath.Join(dir, "variant-a-slop.html"), []byte(`<style>body{font-family:Inter,sans-serif;background:#FAFAF9;color:#10B981}</style><div class="icon-bell"></div>`), 0o644)
				// Alphabetically second, but clean HTML + paired PNG.
				_ = os.WriteFile(filepath.Join(dir, "variant-b-clean.html"), []byte(`<style>body{font-family:"Plus Jakarta Sans",sans-serif;background:#FAF7F2}</style><button><svg></svg></button>`), 0o644)
				_ = os.WriteFile(filepath.Join(dir, "variant-b-clean.png"), []byte("png"), 0o644)
				return runner.RunResponse{OK: true, CLISessionID: "s1", Output: "ok"}
			}
			// Simulate terminal runner failure on prototype.
			return runner.RunResponse{OK: false, ExitCode: 1, Err: "simulated failure"}
		},
	}

	c := core.New(st, reg, fr, ws, vd, nil)
	m, err := c.CreateMission(ctx, core.CreateMissionInput{
		Title: "Auto Pick Craft", PackID: "ui-pick", Goal: "Test", Autonomy: "full",
	})
	if err != nil {
		t.Fatalf("CreateMission: %v", err)
	}
	for i := 1; i <= 3; i++ {
		if err := c.TickMission(ctx, m.ID); err != nil {
			t.Fatalf("tick %d: %v", i, err)
		}
	}
	escs, _ := st.ListEscalations(ctx, m.ID)
	var picked, failed bool
	for _, e := range escs {
		if e.Status == "resolved" && strings.Contains(e.Resolution, "picked=variant-b-clean.html") {
			picked = true
		}
		if e.Status == "open" && e.Code == "TASK_FAILED" {
			failed = true
		}
	}
	if !picked {
		t.Fatalf("expected auto-pick to prefer variant-b-clean.html over slop variant-a-slop.html, got %+v", escs)
	}
	if !failed {
		t.Fatalf("expected open TASK_FAILED escalation on terminal failure, got %+v", escs)
	}
}
