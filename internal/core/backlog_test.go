package core_test

import (
	"testing"

	"loom/internal/core"
)

func TestParseBacklogItems(t *testing.T) {
	md := `---
id: BACKLOG
type: spec
summary: "Coffee POS backlog"
---

| ID | Priority | Title | Goal |
|---|---|---|---|
| BL-001 | P0 | Auth & Roles | Cashier and manager login |
| BL-002 | P1 | Order Cart | Fast add/remove modifiers |
`
	items := core.ParseBacklogItems(md)
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ID != "BL-001" || items[0].Priority != "P0" || items[0].Title != "Auth & Roles" {
		t.Fatalf("unexpected first item: %+v", items[0])
	}
}
