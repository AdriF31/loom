package dag_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"loom/internal/dag"
)

func TestSectionsValidGate(t *testing.T) {
	tmp := t.TempDir()
	briefPath := filepath.Join(tmp, "vault", "30-design", "MSN-1-brief.md")
	_ = os.MkdirAll(filepath.Dir(briefPath), 0o755)

	// Missing required headings fails.
	_ = os.WriteFile(briefPath, []byte("---\nid: B1\ntype: brief\nsummary: \"Short\"\n---\n# Brief\n"), 0o644)
	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-brief.md"},
	}
	res, ok := dag.RunGates(context.Background(), []string{"sections_valid"}, ec)
	if ok || len(res) != 1 {
		t.Fatalf("expected sections_valid failure, got ok=%v res=%+v", ok, res)
	}

	// Complete brief with all required sections passes.
	valid := "---\nid: B1\ntype: brief\nsummary: \"Short\"\n---\n# Brief\n\n## Audience\n\n## User Flows\n\n## Style Dials\n- energy: calm\n\n## Signature Element\nLive waveform in the nav.\n\n## Anti-Patterns\nNo hero-metric cards.\n"
	_ = os.WriteFile(briefPath, []byte(valid), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"sections_valid"}, ec)
	if !ok {
		t.Fatalf("expected sections_valid pass for complete brief")
	}

	// Brief missing Signature Element fails.
	missing := "---\nid: B1\ntype: brief\nsummary: \"Short\"\n---\n# Brief\n\n## Audience\n\n## User Flows\n\n## Style Dials\n- energy: calm\n"
	_ = os.WriteFile(briefPath, []byte(missing), 0o644)
	res, ok = dag.RunGates(context.Background(), []string{"sections_valid"}, ec)
	if ok {
		t.Fatalf("expected sections_valid failure when Signature Element missing")
	}
	if !strings.Contains(res[0].Reason, "Signature Element") {
		t.Fatalf("expected reason to mention Signature Element, got %q", res[0].Reason)
	}
}

func TestCritiqueSectionsValid(t *testing.T) {
	tmp := t.TempDir()
	critPath := filepath.Join(tmp, "vault", "30-design", "MSN-1-critique.md")
	_ = os.MkdirAll(filepath.Dir(critPath), 0o755)

	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-critique.md"},
	}

	// Critique with all 5 required sections passes.
	full := "---\nid: C1\ntype: critique\nsummary: \"Critique\"\n---\n## Accessibility\n✅\n## Responsive\n✅\n## Motion\n✅\n## Copy\n✅\n## Craft\n✅\n"
	_ = os.WriteFile(critPath, []byte(full), 0o644)
	_, ok := dag.RunGates(context.Background(), []string{"sections_valid"}, ec)
	if !ok {
		t.Fatalf("expected sections_valid pass for complete critique")
	}

	// Critique missing Motion section fails.
	partial := "---\nid: C1\ntype: critique\nsummary: \"Critique\"\n---\n## Accessibility\n✅\n## Responsive\n✅\n## Copy\n✅\n## Craft\n✅\n"
	_ = os.WriteFile(critPath, []byte(partial), 0o644)
	res, ok := dag.RunGates(context.Background(), []string{"sections_valid"}, ec)
	if ok {
		t.Fatalf("expected sections_valid failure when Motion section missing")
	}
	if !strings.Contains(res[0].Reason, "Motion") {
		t.Fatalf("expected reason to mention Motion, got %q", res[0].Reason)
	}
}

func TestNotIdenticalGate(t *testing.T) {
	tmp := t.TempDir()
	base := filepath.Join(tmp, "vault", "30-design", "MSN-1-prototype.html")
	polished := filepath.Join(tmp, "vault", "30-design", "MSN-1-polished.html")
	_ = os.MkdirAll(filepath.Dir(base), 0o755)
	_ = os.WriteFile(base, []byte("<html><body>v1</body></html>"), 0o644)
	_ = os.WriteFile(polished, []byte("<html><body>v1</body></html>"), 0o644)

	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-polished.html"},
	}
	res, ok := dag.RunGates(context.Background(), []string{"not_identical:vault/30-design/{{mission}}-prototype.html"}, ec)
	if ok || len(res) != 1 {
		t.Fatalf("expected not_identical failure for identical copy, got ok=%v res=%+v", ok, res)
	}

	_ = os.WriteFile(polished, []byte("<html><body>v2 fixed</body></html>"), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"not_identical:vault/30-design/{{mission}}-prototype.html"}, ec)
	if !ok {
		t.Fatalf("expected not_identical pass when polished differs from baseline")
	}
}

func TestMinVariantsGate(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "vault", "30-design", "MSN-1-variants")
	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-variants"},
	}

	res, ok := dag.RunGates(context.Background(), []string{"min_variants:2"}, ec)
	if ok || len(res) != 1 {
		t.Fatalf("expected min_variants failure on missing dir, got ok=%v res=%+v", ok, res)
	}
	if !strings.Contains(res[0].Reason, dir) {
		t.Fatalf("expected actionable reason with target path, got %q", res[0].Reason)
	}

	_ = os.MkdirAll(filepath.Join(dir, "nested"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("ignore"), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"min_variants:2"}, ec)
	if ok {
		t.Fatal("expected min_variants failure with no html/png artifacts")
	}

	_ = os.WriteFile(filepath.Join(dir, "nested", "variant-1.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "variant-2.html"), []byte("html"), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"min_variants:2"}, ec)
	if !ok {
		t.Fatal("expected min_variants pass with 2 png/html artifacts (including nested)")
	}
}

func makeSplitPNG(vertical bool, light, dark color.RGBA) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 120, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			first := x < 60
			if !vertical {
				first = y < 60
			}
			if first {
				img.Set(x, y, light)
			} else {
				img.Set(x, y, dark)
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TestDistinctVariantsGate(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "vault", "30-design", "MSN-1-variants")
	_ = os.MkdirAll(dir, 0o755)
	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-variants"},
	}

	blueLight := color.RGBA{180, 210, 245, 255}
	blueDark := color.RGBA{25, 55, 120, 255}
	amberLight := color.RGBA{245, 210, 140, 255}
	amberDark := color.RGBA{120, 60, 15, 255}

	// Two recolored clones of the same vertical split must NOT count as distinct.
	_ = os.WriteFile(filepath.Join(dir, "v1.png"), makeSplitPNG(true, blueLight, blueDark), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "v2-recolor.png"), makeSplitPNG(true, amberLight, amberDark), 0o644)
	res, ok := dag.RunGates(context.Background(), []string{"distinct_variants:2"}, ec)
	if ok || len(res) != 1 {
		t.Fatalf("expected distinct_variants failure for recolored clones, got ok=%v res=%+v", ok, res)
	}
	if !strings.Contains(res[0].Reason, "found 1 distinct variant layouts") {
		t.Fatalf("unexpected reason: %q", res[0].Reason)
	}

	// A genuinely different geometry (horizontal split) passes.
	_ = os.WriteFile(filepath.Join(dir, "v3-split.png"), makeSplitPNG(false, blueLight, blueDark), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"distinct_variants:2"}, ec)
	if !ok {
		t.Fatal("expected distinct_variants pass with 2 distinct layouts")
	}
}

func TestCritiqueFixesGate(t *testing.T) {
	tmp := t.TempDir()
	vd := filepath.Join(tmp, "vault", "30-design")
	_ = os.MkdirAll(vd, 0o755)
	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-polish.md"},
	}
	critique := "## PASS / FAIL Findings\n### ❌ FAIL: WCAG AA Contrast\n- gray too light\n### ❌ FAIL: Responsive Reflow (360 / 768 / 1280)\n- overflow on mobile\n"
	_ = os.WriteFile(filepath.Join(vd, "MSN-1-critique.md"), []byte(critique), 0o644)
	_ = os.WriteFile(filepath.Join(vd, "MSN-1-polish.md"), []byte("# Polish\nCosmetic spacing tweaks only.\n"), 0o644)

	res, ok := dag.RunGates(context.Background(), []string{"critique_fixes"}, ec)
	if ok || len(res) != 1 {
		t.Fatalf("expected critique_fixes failure on report that ignores FAILs, got ok=%v res=%+v", ok, res)
	}
	if !strings.Contains(res[0].Reason, "WCAG AA Contrast") {
		t.Fatalf("unexpected reason: %q", res[0].Reason)
	}

	polish := "# Polish\n### 1. WCAG AA Contrast\nRaised body text to 7:1.\n### 2. Responsive Reflow\nVerified 360 768 1280 breakpoints with zero overflow.\n"
	_ = os.WriteFile(filepath.Join(vd, "MSN-1-polish.md"), []byte(polish), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"critique_fixes"}, ec)
	if !ok {
		t.Fatal("expected critique_fixes pass when every FAIL item is addressed")
	}
}

func TestHTMLCraftGate(t *testing.T) {
	tmp := t.TempDir()
	dir := filepath.Join(tmp, "vault", "30-design", "MSN-1-variants")
	_ = os.MkdirAll(dir, 0o755)
	ec := dag.EvalContext{
		WorkspacePath: tmp,
		VaultPath:     filepath.Join(tmp, "vault"),
		MissionID:     "MSN-1",
		Writes:        []string{"vault/30-design/{{mission}}-variants"},
	}

	slop := `<html><head><style>
body { font-family: Inter, sans-serif; background: #FAFAF9; color: #111; }
.panel { border: 1px solid #E5E5E5; }
.card { border: 1px solid #E5E5E5; }
.accent { color: #10B981; }
</style></head><body>
<h1>Good morning, Alex 👋</h1>
<div class="icon-bell"></div>
<div class="panel"><div class="card">Nested</div></div>
</body></html>`
	_ = os.WriteFile(filepath.Join(dir, "bad.html"), []byte(slop), 0o644)

	res, ok := dag.RunGates(context.Background(), []string{"html_craft"}, ec)
	if ok || len(res) != 1 {
		t.Fatalf("expected html_craft failure for slop HTML, got ok=%v res=%+v", ok, res)
	}
	for _, want := range []string{"Inter", "empty icon/avatar", "#10B981", "nested bordered", "emoji glyph"} {
		if !strings.Contains(res[0].Reason, want) {
			t.Fatalf("expected reason to mention %q, got %q", want, res[0].Reason)
		}
	}

	clean := `<html><head><style>
body { font-family: "Plus Jakarta Sans", sans-serif; background: #FAF7F2; color: #1C1917; }
.card { border: 1px solid #DDD6CA; }
</style></head><body>
<button class="icon-bell"><svg viewBox="0 0 24 24"></svg></button>
<div class="card">Clean single layer</div>
</body></html>`
	_ = os.WriteFile(filepath.Join(dir, "bad.html"), []byte(clean), 0o644)
	if res, ok = dag.RunGates(context.Background(), []string{"html_craft"}, ec); !ok {
		t.Fatalf("expected html_craft pass for clean HTML, got %+v", res)
	}
}
