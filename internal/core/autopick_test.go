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

func TestAutoPickSmartPrefersHigherTasteSignals(t *testing.T) {
	ctx := context.Background()
	ws := t.TempDir()
	vd := filepath.Join(ws, "vault")
	designDir := filepath.Join(vd, "30-design")
	varDir := filepath.Join(designDir, "MSN-1-variants")
	tasteDir := filepath.Join(vd, "50-decisions")
	_ = os.MkdirAll(varDir, 0o755)
	_ = os.MkdirAll(tasteDir, 0o755)

	brief := "---\nid: B1\ntype: brief\nsummary: \"Brief\"\n---\n## Design Tokens\n- bg: #0F1115\n- accent: #7C5CFF\n"
	_ = os.WriteFile(filepath.Join(designDir, "MSN-1-brief.md"), []byte(brief), 0o644)
	_ = os.WriteFile(filepath.Join(tasteDir, "TASTE.md"), []byte("# Taste\n- preferred_world: dark\n"), 0o644)

	// Alphabetically first, clean HTML, but minimal craft signals.
	_ = os.WriteFile(filepath.Join(varDir, "variant-a-plain.html"), []byte(`<title>Plain</title><style>body{font-family:"Karla",sans-serif;background:#ffffff}</style><main><p>Basic</p></main>`), 0o644)
	// Alphabetically second, matches brief tokens + preferred dark world + reduced-motion + tabular-nums + polish + SVGs.
	rich := `<title>Dark Studio</title><link href="https://fonts.googleapis.com/css2?family=Syne&family=DM+Sans"><style>:root{--bg:#0f1115;--accent:#7c5cff}::selection{background:#7c5cff}input{caret-color:#7c5cff}.n{font-variant-numeric:tabular-nums}@media(prefers-reduced-motion:reduce){*{animation:none}}</style><nav></nav><main><svg></svg><svg></svg><svg></svg><svg></svg><svg></svg><svg></svg></main>`
	_ = os.WriteFile(filepath.Join(varDir, "variant-b-dark-studio.html"), []byte(rich), 0o644)

	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	c := New(st, &pack.Registry{}, &runner.FakeRunner{}, ws, vd, nil)
	res := c.autoPickDirectionSmart(ctx, store.Mission{
		ID:            "MSN-1",
		Goal:          "Build LMS dashboard",
		WorkspacePath: ws,
		VaultPath:     vd,
	})
	if !strings.Contains(res, "picked=variant-b-dark-studio.html") {
		t.Fatalf("expected variant-b-dark-studio.html to win 0-token taste scoring, got %q", res)
	}
	if !strings.Contains(res, "reason=") {
		t.Fatalf("expected reason in resolution, got %q", res)
	}
}

func TestRecordTasteFeedbackDeduplicates(t *testing.T) {
	vd := t.TempDir()
	tastePath := filepath.Join(vd, "50-decisions", "TASTE.md")
	_ = os.MkdirAll(filepath.Dir(tastePath), 0o755)
	_ = os.WriteFile(tastePath, []byte("# Personal Taste Memory\n\n## Like\n- Crisp typography\n"), 0o644)

	recordTasteFeedback(vd, "MSN-1", "pick", "variant-b-dark-studio.html")
	recordTasteFeedback(vd, "MSN-1", "pick", "variant-b-dark-studio.html")
	recordTasteFeedback(vd, "MSN-1", "avoid", "too bright header")

	raw, err := os.ReadFile(tastePath)
	if err != nil {
		t.Fatalf("read TASTE.md: %v", err)
	}
	s := string(raw)
	if strings.Count(s, "variant-b-dark-studio.html") != 1 {
		t.Fatalf("expected deduplicated pick entry, got:\n%s", s)
	}
	if !strings.Contains(s, "## Learned") || !strings.Contains(s, "[MSN-1 avoid] too bright header") {
		t.Fatalf("expected learned avoid entry, got:\n%s", s)
	}
}
