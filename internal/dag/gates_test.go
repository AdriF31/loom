package dag_test

import (
	"context"
	"os"
	"path/filepath"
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

	// Complete brief passes.
	valid := "---\nid: B1\ntype: brief\nsummary: \"Short\"\n---\n# Brief\n\n## Audience & Primary Job\n\n## User Flows & State Matrix\n\n## Style Dials\n"
	_ = os.WriteFile(briefPath, []byte(valid), 0o644)
	_, ok = dag.RunGates(context.Background(), []string{"sections_valid"}, ec)
	if !ok {
		t.Fatalf("expected sections_valid pass for complete brief")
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
