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
