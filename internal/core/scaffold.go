package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"loom/internal/store"
)

var vaultTemplates = map[string]string{
	"spec.md": `---
id: SPEC-001
type: spec
mission: MSN-000
status: draft
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [spec]
---

# Spec Title

## Scope & Goal

## Contract / Acceptance Criteria

## Risks & Open Questions
`,
	"brief.md": `---
id: BRIEF-001
type: brief
mission: MSN-000
status: draft
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [design]
---

# Design Brief

Surface Mode: Persuade | Operate | Read | Experience

## Audience
_Who uses this and what is their primary job-to-be-done?_

## User Flows
_Key screens/states the design must cover, with entry and exit conditions._

## Style Dials
- energy: balanced
- density: comfortable
- motion: tactile
- typography: geometric
- palette_mode: dark-studio

## Design Tokens
- bg: #0F1115
- surface: #161920
- ink: #ECEEF2
- muted: #8D94A5
- border: #262B36
- accent: #E85D3F
- fonts: "Space Grotesk" (display), "Plus Jakarta Sans" (body)
- elevation: 1px hairline border OR subtle shadow (never both, never nested)

## Signature Element
_One visual detail unique to this product that cannot appear in a generic template (e.g. "a live waveform in the nav", "drag-to-reorder rows with a rubber-band spring"). Be specific._

## Anti-Patterns
_What must never appear in this design (e.g. "no hero-metric cards", "no gradient text", "no purple brand color", "no monospace as decoration"). Be specific to this project._
`,
	"research.md": `---
id: RES-001
type: research
mission: MSN-000
status: draft
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [research]
---

# Research Note

## Key Findings (Sourced)

## Sources & Dates

## Conflicts / Uncertainties
`,
	"decision.md": `---
id: DEC-001
type: decision
mission: MSN-000
status: approved
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [decision]
---

# Decision Title

## Context

## Options Considered

## Chosen Option & Trade-offs
`,
	"critique.md": `---
id: CRT-001
type: critique
mission: MSN-000
status: draft
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [critique]
---

# Design Critique

## Accessibility
_WCAG AA: body contrast >= 4.5:1, large text >= 3:1, focus visible, no color-only state. Mark each finding ❌ FAIL or ✅ PASS._

## Responsive
_Inspect at 360 / 768 / 1280 px: overflow, truncation, tap targets >= 44px, layout collapse. Mark each ❌ FAIL or ✅ PASS._

## Motion
_Transitions intentional and reduced-motion respected; no infinite loops, no layout jank. Mark each ❌ FAIL or ✅ PASS._

## Copy
_No lorem ipsum, placeholder text, or generic labels ("Welcome back, User!"). Copy matches the product's voice and surface mode. Mark each ❌ FAIL or ✅ PASS._

## Craft
_No slop patterns (card-grid default, gradient text, decorative glass, nested cards, emoji icons). Signature element present. Mark each ❌ FAIL or ✅ PASS._
`,
	"qa-report.md": `---
id: QA-001
type: critique
mission: MSN-000
status: draft
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [qa]
---

# QA Verification Report

## Commands Run & Output

## Findings & Risks

## Verdict (PASS | FAIL)
`,
	"market-report.md": `---
id: MKT-001
type: report
mission: MSN-000
status: draft
summary: "One-line summary (<= 160 chars)."
links: ["[[PRJ-000]]"]
tags: [market-research]
---

# Executive Market Report

## Observed Facts

## Comparison Matrix

## Insights & Downside Risks

## Strategic Recommendation (Confidence: High | Medium | Low)
`,
}

// EnsureProjectScaffold non-destructively creates missing documentation, templates, skill symlinks,
// and FigCraft headless MCP config inside a project directory.
func (c *Core) EnsureProjectScaffold(p store.Project) {
	dirs := []string{
		filepath.Join(p.VaultPath, "00-inbox"),
		filepath.Join(p.VaultPath, "10-missions"),
		filepath.Join(p.VaultPath, "20-research"),
		filepath.Join(p.VaultPath, "30-design"),
		filepath.Join(p.VaultPath, "40-specs"),
		filepath.Join(p.VaultPath, "50-decisions"),
		filepath.Join(p.VaultPath, "90-templates"),
	}
	if p.PackID == "software-engineering" {
		dirs = append(dirs, filepath.Join(p.DirPath, "docs", "user"))
	}
	for _, d := range dirs {
		_ = os.MkdirAll(d, 0o755)
	}

	// Write README.md and AGENTS.md only if missing (never overwrite user edits).
	readme := fmt.Sprintf(`# %s

- **Preset:** `+"`%s`"+`
- **Project ID:** `+"`%s`"+`
- **Purpose:** %s
- **Goal:** %s

## Structure
- `+"`vault/`"+` — Open this folder directly in **Obsidian** (no plugins required).
  - `+"`10-missions/PROJECT.md`"+` — Project root note
  - `+"`20-research/`"+` — Atomic research, competitor, and draft notes
  - `+"`30-design/`"+` — Design briefs, `+"`design.figcraft`"+`, PNG/HTML variant exports, critiques
  - `+"`40-specs/`"+` — Specs, outlines, synthesis, QA reports
  - `+"`50-decisions/`"+` — Decisions & trade-off records
  - `+"`90-templates/`"+` — Atomic note templates
- `+"`AGENTS.md`"+` — Operating rules for AI agents (`+"`kiro`"+`, `+"`claude`"+`, `+"`agy`"+`)
- `+"`docs/user/`"+` — End-user documentation (software-engineering preset)
`, p.Name, p.PackID, p.ID, strings.TrimSpace(p.Description), strings.TrimSpace(p.Goal))
	writeIfMissing(filepath.Join(p.DirPath, "README.md"), readme)

	agents := fmt.Sprintf(`# AGENTS.md — %s

Preset: `+"`%s`"+` | Project ID: `+"`%s`"+`

1. **Obsidian frontmatter required:** Every markdown note written in `+"`vault/`"+` must start with YAML frontmatter: `+"`id`"+`, `+"`type`"+`, `+"`mission`"+`, `+"`status`"+`, `+"`summary`"+` (<= 160 chars), `+"`links`"+` (`+"`[[wikilinks]]`"+`).
2. **Stay in write scope:** Write only inside the target paths declared in the Context Packet.
3. **Reuse templates:** Follow `+"`vault/90-templates/`"+` for consistent atomic notes.
4. **Safety:** Never run `+"`rm -rf`"+`, `+"`git push --force`"+`, `+"`git reset --hard`"+`, or `+"`sudo`"+`.
5. **Skills:** Agent-native symlinks live in `+"`.kiro/skills/`"+`, `+"`.claude/skills/`"+`, and `+"`.agents/skills/`"+`.
6. **UI/UX:** When FigCraft headless MCP is configured, call `+"`agent_folders`"+` first, save `+"`design.figcraft`"+` in `+"`vault/30-design/`"+`, and export PNG/HTML previews into `+"`vault/30-design/<mission>-variants/`"+`.
`, p.Name, p.PackID, p.ID)
	writeIfMissing(filepath.Join(p.DirPath, "AGENTS.md"), agents)

	// Write personal taste memory template only if missing (never overwrite user edits).
	taste := `---
id: TASTE
type: decision
mission: GLOBAL
status: active
summary: "Personal visual taste memory (7 Impeccable dimensions) injected into design briefs, variants, critique, and polish."
tags: [design, taste]
---

# Personal Taste Memory

## Like
- Typography: distinct display (line-height 1.05–1.15, tracking -0.02em) + readable body (1.5–1.6, 65–72ch), tabular-nums on KPIs/numbers
- Color & Surface: one intentional dominant surface (warm cream, tinted stone, or deep studio dark); muted text tinted from ink/surface (>= 4.5:1); max 1–2 accents
- Layout & Rhythm: asymmetric hierarchy readable in 1 second; 4/8px spacing scale; inter-group gap >= 2x intra-group gap; single elevation layer
- Motion: 1 authored motion signature per product, exponential ease-out entrances, spring only for tactile feedback, prefers-reduced-motion respected
- Iconography & Polish: crisp inline <svg> (stroke 1.75–2), ::selection, caret-color, scrollbar-color, focus-visible >= 3:1
- Copy: authentic domain voice anchored to the user's real task

## Avoid
- Inter default, monospace-as-costume, #F5F5F5 + #10B981 SaaS clichés, rainbow card grids
- Nested bordered cards, repetitive 3-up uniform stat cards, gradient text, decorative frosted glass
- Empty icon/avatar placeholder boxes, emoji-as-UI-icons, perpetual infinite bounce/pulse loops
- Generic greetings ("Welcome back, User!"), lorem ipsum, or leaked internal spec wording

## Anchors
- Replace with 2–3 products/URLs you admire (e.g. Linear precision, Stripe Press editorial warmth, Raycast tactile dark, Notion Calendar airy calm)
`
	if p.PackID == "ui-ux-design" || p.PackID == "software-engineering" {
		writeIfMissing(filepath.Join(p.VaultPath, "50-decisions", "TASTE.md"), taste)
	}

	for name, body := range vaultTemplates {
		writeIfMissing(filepath.Join(p.VaultPath, "90-templates", name), body)
	}

	// Keep skill symlinks fresh for kiro, claude, and agy.
	for _, rel := range []string{".kiro/skills", ".agents/skills", ".claude/skills"} {
		src := filepath.Join(c.defaultWorkspace, rel)
		dst := filepath.Join(p.DirPath, rel)
		if info, err := os.Stat(src); err == nil && info.IsDir() {
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err == nil {
				_ = os.Remove(dst)
				_ = os.Symlink(src, dst)
			}
		}
	}

	if usesFigCraft(p.PackID) {
		_ = EnsureProjectFigCraftMCP(p.DirPath, p.VaultPath)
	}
}

// SyncAllProjects refreshes missing scaffold docs, templates, skills, and FigCraft MCP configs
// across all registered projects in SQLite.
func (c *Core) SyncAllProjects(ctx context.Context) int {
	projs, err := c.Store.ListProjects(ctx)
	if err != nil {
		return 0
	}
	for _, p := range projs {
		if _, err := os.Stat(p.DirPath); err != nil {
			continue
		}
		c.EnsureProjectScaffold(p)
	}
	return len(projs)
}

func writeIfMissing(path, content string) {
	if _, err := os.Stat(path); err == nil {
		return
	}
	_ = os.WriteFile(path, []byte(content), 0o644)
}
