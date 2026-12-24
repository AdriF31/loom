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

func TestStructuredAskOneHopAndMaxHops(t *testing.T) {
	ctx := context.Background()
	ws := t.TempDir()
	vd := filepath.Join(ws, "vault")
	_ = os.MkdirAll(vd, 0o755)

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

	fr := &runner.FakeRunner{
		Fn: func(_ context.Context, req runner.RunRequest) runner.RunResponse {
			return runner.RunResponse{OK: true, Output: "Use cookie sessions for local web security."}
		},
	}
	c := core.New(st, reg, fr, ws, vd, nil)
	m, err := c.CreateMission(ctx, core.CreateMissionInput{
		Title:  "Auth Q&A",
		PackID: "software-engineering",
		Goal:   "Build auth",
	})
	if err != nil {
		t.Fatalf("CreateMission: %v", err)
	}
	tasks, _ := st.ListTasks(ctx, m.ID)
	var fe store.Task
	for _, tk := range tasks {
		if tk.NodeID == "frontend" {
			fe = tk
			break
		}
	}

	ask, ok := core.ParseAskDirective("stuck\nLOOM_ASK: {\"to\":\"architect\",\"question\":\"Cookie or JWT?\",\"options\":[\"cookie\",\"jwt\"]}")
	if !ok || ask.To != "architect" {
		t.Fatalf("ParseAskDirective failed: %+v ok=%v", ask, ok)
	}

	// 1st hop succeeds and writes DEC-*.md.
	requeue, err := c.HandleStructuredAsk(ctx, m, reg.Packs["software-engineering"], fe, ask)
	if err != nil || !requeue {
		t.Fatalf("1st ask expected requeue=true, got (%v, %v)", requeue, err)
	}
	decs, _ := filepath.Glob(filepath.Join(vd, "50-decisions", "DEC-ASK-*.md"))
	if len(decs) != 1 {
		t.Fatalf("expected 1 decision note written, got %d", len(decs))
	}

	// 2nd hop on same task escalates to human (max_hops = 1).
	requeue, err = c.HandleStructuredAsk(ctx, m, reg.Packs["software-engineering"], fe, ask)
	if err != nil || requeue {
		t.Fatalf("2nd ask expected escalation (requeue=false), got (%v, %v)", requeue, err)
	}
	escs, _ := st.ListEscalations(ctx, m.ID)
	if len(escs) != 1 || escs[0].Code != "MAX_HOPS" {
		t.Fatalf("expected MAX_HOPS escalation, got %+v", escs)
	}
}
