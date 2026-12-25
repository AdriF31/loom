package vault_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"loom/internal/pack"
	"loom/internal/store"
	"loom/internal/vault"
)

func TestIndexAndOneHopContextPacket(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	tmp := t.TempDir()
	notes := map[string]string{
		"MSN-001.md": "---\nid: MSN-001\ntype: mission\nmission: MSN-001\nstatus: active\nsummary: \"Build pricing brief.\"\nlinks: [\"[[CMP-001]]\"]\n---\nMission root.\n",
		"CMP-001.md": "---\nid: CMP-001\ntype: competitor\nmission: MSN-001\nstatus: draft\nsummary: \"Competitor A charges $19/mo.\"\nlinks: [\"[[FAR-999]]\"]\n---\nBody.\n",
		"FAR-999.md": "---\nid: FAR-999\ntype: research\nmission: MSN-001\nstatus: draft\nsummary: \"Two hops away — should stay excluded.\"\n---\nFar.\n",
	}
	for name, content := range notes {
		if err := os.WriteFile(filepath.Join(tmp, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	n, err := vault.IndexVault(ctx, st, tmp)
	if err != nil || n != 3 {
		t.Fatalf("IndexVault = (%d, %v), want (3, nil)", n, err)
	}

	pkt, err := vault.BuildContextPacket(ctx, st, vault.PacketRequest{
		MissionID:   "MSN-001",
		MissionGoal: "Analyze competitor pricing",
		Node: pack.Node{
			ID:        "synthesis",
			Role:      "analyst-lead",
			Writes:    []string{"vault/40-specs/MSN-001-synthesis.md"},
			PostGates: []string{"file_exists", "frontmatter_valid"},
		},
		Skills: []*pack.Skill{
			{ID: "market-synthesis", Source: "local", Body: "Triangulate across >=2 signals."},
		},
	})
	if err != nil {
		t.Fatalf("BuildContextPacket: %v", err)
	}
	if pkt.Bytes > vault.DefaultMaxPacketBytes {
		t.Fatalf("packet exceeds budget: %d bytes", pkt.Bytes)
	}
	if !strings.Contains(pkt.Markdown, "CMP-001") {
		t.Fatalf("expected 1-hop note CMP-001 in packet")
	}
	if strings.Contains(pkt.Markdown, "FAR-999") {
		t.Fatalf("2-hop note FAR-999 leaked into 1-hop packet")
	}
	if !strings.Contains(pkt.Markdown, "market-synthesis") {
		t.Fatalf("expected active skill market-synthesis in packet")
	}
}

func TestPacketDirectoryOutputContract(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	pkt, err := vault.BuildContextPacket(ctx, st, vault.PacketRequest{
		MissionID:   "MSN-1",
		MissionGoal: "Create variant directions",
		Node: pack.Node{
			ID:        "variants",
			Role:      "designer",
			Writes:    []string{"vault/30-design/{{mission}}-variants"},
			PostGates: []string{"min_variants:2"},
		},
	})
	if err != nil {
		t.Fatalf("BuildContextPacket: %v", err)
	}
	for _, want := range []string{
		"Output Contract (Save to Disk Before Finishing)",
		"vault/30-design/MSN-1-variants is a DIRECTORY",
		"in-memory documents alone fail post-gates",
		"at least N .html/.png files",
	} {
		if !strings.Contains(pkt.Markdown, want) {
			t.Fatalf("packet missing output contract guidance %q", want)
		}
	}
	if pkt.Bytes > vault.DefaultMaxPacketBytes {
		t.Fatalf("packet exceeds budget: %d bytes", pkt.Bytes)
	}
}

func TestPacketInjectsCommittedVisualWorld(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	tmp := t.TempDir()
	vd := filepath.Join(tmp, "vault", "30-design")
	_ = os.MkdirAll(vd, 0o755)
	brief := "---\nid: B1\ntype: brief\nsummary: \"Brief\"\n---\nSurface Mode: Operate\n\n## Style Dials\n- energy: calm\n- density: comfortable\n- typography: humanist\n"
	_ = os.WriteFile(filepath.Join(vd, "MSN-1-brief.md"), []byte(brief), 0o644)

	d := vault.ExtractDirection([]byte(brief))
	if d.SurfaceMode != "Operate" || !strings.Contains(d.StyleDials, "energy: calm") {
		t.Fatalf("unexpected direction: %+v", d)
	}

	pkt, err := vault.BuildContextPacket(ctx, st, vault.PacketRequest{
		MissionID:   "MSN-1",
		MissionGoal: "Build prototype",
		RootDir:     tmp,
		VaultPath:   filepath.Join(tmp, "vault"),
		Node: pack.Node{
			ID:        "prototype",
			Role:      "designer",
			Reads:     []string{"vault/30-design/{{mission}}-brief.md"},
			PostGates: []string{"file_exists"},
		},
		Skills: []*pack.Skill{
			{ID: "impeccable", Source: "~/.gemini/config/skills/impeccable", Inline: true, Path: "skills/impeccable/SKILL.md", Body: "# Impeccable craft floor\nRefuse generic card grids."},
		},
	})
	if err != nil {
		t.Fatalf("BuildContextPacket: %v", err)
	}
	for _, want := range []string{
		"## Committed Visual World (from Brief)",
		"- Surface mode: Operate",
		"energy: calm",
		"Impeccable craft floor",
	} {
		if !strings.Contains(pkt.Markdown, want) {
			t.Fatalf("packet missing %q", want)
		}
	}
}

func TestInlineSkillSurvivesTightPacketBudget(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	longRole := strings.Repeat("Rule line for designer workflow. ", 80)
	pkt, err := vault.BuildContextPacket(ctx, st, vault.PacketRequest{
		MissionID:   "MSN-9",
		MissionGoal: "Design dashboard",
		RolePrompt:  longRole,
		LastError:   "Retry after gate failure.",
		MaxBytes:    2048,
		Node: pack.Node{
			ID:        "variants",
			Role:      "designer",
			Writes:    []string{"vault/30-design/{{mission}}-variants"},
			PostGates: []string{"html_craft"},
		},
		Skills: []*pack.Skill{
			{ID: "impeccable", Inline: true, Path: "skills/impeccable/SKILL.md", Body: "# Impeccable\nRefuse flat slop."},
		},
	})
	if err != nil {
		t.Fatalf("BuildContextPacket: %v", err)
	}
	if !strings.Contains(pkt.Markdown, "Refuse flat slop.") {
		t.Fatalf("expected inline skill body to remain inlined under tight packet budget")
	}
}

func TestPacketInjectsTasteMemoryAndScreenshots(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	tmp := t.TempDir()
	tasteDir := filepath.Join(tmp, "50-decisions")
	shotDir := filepath.Join(tmp, "30-design", "MSN-42-screenshots")
	_ = os.MkdirAll(tasteDir, 0o755)
	_ = os.MkdirAll(shotDir, 0o755)
	_ = os.WriteFile(filepath.Join(tasteDir, "TASTE.md"), []byte("# Taste\n\n## Like\n- Warm editorial serif\n\n## Avoid\n- Rainbow SaaS cards\n"), 0o644)
	_ = os.WriteFile(filepath.Join(shotDir, "desktop-1280.png"), []byte("png"), 0o644)

	pkt, err := vault.BuildContextPacket(ctx, st, vault.PacketRequest{
		MissionID:   "MSN-42",
		MissionGoal: "Critique LMS prototype",
		VaultPath:   tmp,
		Node:        pack.Node{ID: "critique", Role: "critic"},
	})
	if err != nil {
		t.Fatalf("BuildContextPacket: %v", err)
	}
	for _, want := range []string{
		"## Personal Taste Memory (from TASTE.md)",
		"[LIKE] Warm editorial serif",
		"[AVOID] Rainbow SaaS cards",
		"## Rendered Screenshots (Inspect Visually)",
		"desktop-1280.png",
	} {
		if !strings.Contains(pkt.Markdown, want) {
			t.Fatalf("packet missing %q", want)
		}
	}
}
