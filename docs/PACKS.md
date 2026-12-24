# Loom — Domain Packs Specification

**Version:** 0.2.0  
**Date:** 2026-12-24

Every workflow in Loom is a **declarative Domain Pack** inside `packs/<pack-id>/`. Adding a new domain requires zero changes to the Go core engine.

## 1. Pack Folder Structure
```text
packs/<pack-id>/
├── pack.yaml            # DAG nodes, edges, roles, model tiers, gates, outputs
└── roles/               # Compact role prompts (<= 20-30 lines each!)
    ├── designer.md
    └── ...
```

Project-level atomic note templates (`spec`, `brief`, `research`, `decision`, `critique`, `qa-report`, `market-report`) are scaffolded automatically under `<project>/vault/90-templates/` by `internal/core/scaffold.go`.

## 2. `pack.yaml` Schema (Concept)
```yaml
id: ui-ux-design
title: UI/UX Design Studio
description: Distinct visual worlds, interactive variants, human pick, prototype, critique, polish, and human signoff.
autonomy_default: checkpoint-design
nodes:
  - id: brief
    role: strategist
    tier: standard
    reads: ["vault/10-missions/PROJECT.md"]
    writes: ["vault/30-design/{{mission}}-brief.md"]
    post_gates: ["file_exists", "frontmatter_valid", "sections_valid"]
  - id: variants
    role: designer
    tier: deep
    depends_on: [brief]
    reads: ["vault/30-design/{{mission}}-brief.md"]
    writes: ["vault/30-design/{{mission}}-variants"]
    post_gates: ["min_variants:2", "distinct_variants:2"]
  - id: human_pick
    kind: checkpoint
    depends_on: [variants]
    prompt: "Select your preferred visual world or request token mixing in Variant Explorer."
```

## 3. The 4 MVP Domain Packs

### 3.1 `software-engineering`
**Goal:** Plan, design (if UI), implement in parallel worktrees, verify independently, write user docs, and hand off for human signoff.

```text
plan ──► design_variants ──► human_pick ──► [backend || frontend] ──► auto_gate (0-tok) ──► verify ──► user_docs ──► human_signoff
```
- **Roles:** `architect`, `designer` (FigCraft headless + Variant Explorer if UI), `backend`, `frontend`, `verifier`, `tech-writer` (`user_docs` under `docs/user/`).
- **Token wins:** `plan + spec + ADR` batched into 1 run; `backend` & `frontend` run in parallel via **git worktrees**; `lint + unit tests + build` run as **0-token gates** before `verifier` is ever called; `systematic-debugging` only injects on retries (`attempt_count > 0`).
- **Vault & repo outputs:** `spec`, `decision`, `design-brief`, `design.figcraft`, `qa-report`, `docs/user/`.

### 3.2 `ui-ux-design`
**Goal:** Produce genuinely distinct, non-slop, interactive UI directions in FigCraft headless MCP, critique rigorously, polish **without overwriting baseline**, and hand off for human review.

```text
brief ──► variants ──► human_pick ──► prototype ──► critique ──► polish ──► human_signoff
```
- **Roles:** `strategist` (brief + Style Dials), `designer` (variants, prototype, polish), `critic` (`figcraft-review` 100-pt audit).
- **Assigned skills:** `strategist` → `impeccable`, `research-sourcing`, `caveman` · `designer` → `figcraft-headless` (stage-routed to `figcraft-builder`, `figcraft-icons`, `figcraft-svg`, `figcraft-typography`, `figcraft-prototyper`, `figcraft-motion`), `impeccable`, `prod-frontend`, `caveman` · `critic` → `figcraft-headless` (`figcraft-review`), `impeccable`, `verification-before-completion`, `caveman`. (Full matrix: [SKILLS.md](SKILLS.md)).
- **Non-slop & FigCraft rules:**
  - `variants`: distinct layout geometry per variant (never recolored clones), 4–6 realistic items, `360 / 768 / 1280 px`, WCAG AA contrast, real icons/vectors (no blank ellipses), `clip: true`, zero overflow (`children + gap + padding <= parent`), `screenshot` check before saving.
  - `prototype`: complete state frames (`loading`, `empty`, `error` — zero `0`-child empty frames). Saves baseline **`{{mission}}-prototype.html`** and **`design.figcraft`**.
  - `critique`: audits both `design.figcraft` and `prototype.html` via `figcraft-review`.
  - `polish`: **preserves baseline files**; re-opens `design.figcraft`, fixes every `FAIL` item, and writes **`{{mission}}-polished.html`**, **`design-polished.figcraft`**, and **`{{mission}}-polish.md`**.
  - `human_signoff`: user inspects **Before / After** side-by-side in **Outputs** and either clicks **`Approve & Complete`** or writes feedback and clicks **`Request Changes`** (writes `vault/50-decisions/REVIEW-<mission>.md`, re-queues `polish` with the feedback, and re-opens `human_signoff` after completion).

### 3.3 `research-writing`
**Goal:** Turn a topic or question into sourced, atomic Obsidian notes and a polished written piece.

```text
scope ──► [gather_primary || gather_counterpoints] ──► cite_check (0-tok) ──► outline ──► draft ──► fact_check ──► polish ──► human_signoff
```
- **Roles:** `editor`, `researcher`, `writer`, `checker`.
- **Token wins:** Parallel researchers write compact atomic Obsidian notes (`summary` ≤ 160 chars). The `writer` receives only the outline + 1-hop note summaries, never raw web dumps.
- **Vault outputs:** `source`, `research`, `outline`, `draft`, `final-article`.

### 3.4 `market-research`
**Goal:** Analyze a market, competitors, pricing, and audience signals into an evidence-backed strategy report.

```text
questions ──► [competitors || pricing || audience] ──► matrix_check (0-tok) ──► synthesis ──► fact_check ──► report ──► human_signoff
```
- **Roles:** `analyst-lead`, `scout`, `strategist`, `checker`.
- **Token wins:** Each parallel `scout` writes structured frontmatter + concise bullet evidence to Obsidian; synthesis reads only the linked atomic notes + comparison matrix.
- **Vault outputs:** `signal`, `competitor`, `matrix`, `market-report`.
