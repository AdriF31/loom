# Loom — Design Document

**Date:** 2026-12-24  
**Status:** Draft — awaiting user approval  
**Project Root:** `/Users/dry/.gemini/antigravity/scratch/loom`

---

## 1. Intent & Why

Build **Loom**, a new, standalone, **multi-domain autonomous agent orchestration system** built from scratch.

Key problems in naive CLI orchestrators that Loom directly solves:
1. **Token waste & inefficiency:** Naive setups cold-start a new CLI process (`agy -p` / `kiro-cli chat`) for every micro-step, have no cross-step session reuse, load large instruction/skill files on every run, use markdown tables as the only state bus, and run 10–13+ sequential LLM calls per feature.
2. **Rigid, homogenous ("slop") design output:** Using `antislop` strictly as a *filter* (not a style selector) with a rigid `ENERGY 1 / RHYTHM 2 / MOTION 1` monitor aesthetic and single-pass static HTML mockups causes designs to converge toward safe, flat templates.
3. **Dated monitor UI:** Vanilla JS + flat CSS polling every 4 seconds lacks real-time interactivity, visual workflow clarity, design variant exploration, knowledge-graph visibility, and modern polish.
4. **Software-only gravity:** Most existing agent orchestrators are heavily shaped around software engineering alone.

Loom is designed from day one as a **domain-agnostic orchestration engine** with declarative Domain Packs, **CLI-based execution** (reusing existing logged-in agent CLIs with zero extra API fees), **SQLite + Obsidian Vault** dual-layer memory, **interactive non-slop design exploration**, and a **modern real-time web workbench**.

---

## 2. Goals, Non-Goals & Anti-Goals

### Goals
- **Ultra-low token usage on CLI runners:** Cut unnecessary CLI invocations and prompt bloat via deterministic code routing (0 tokens), Obsidian 1-hop context packing, session resume, role batching, and CLI model tiering.
- **Native multi-domain MVP (4 packs):**
  - `software-engineering`
  - `ui-ux-design`
  - `research-writing`
  - `market-research`
- **Shared Obsidian Vault memory:** Store human-readable artifacts, research notes, decisions, and design briefs as atomic markdown files with YAML frontmatter and `[[wikilinks]]`, browsable and editable directly in Obsidian with zero required plugins.
- **Non-slop, interactive, varied design:** Replace static single-pass mockups with a **Variant Explorer & Style Dials** flow (2–3 distinct visual directions + interactive preview + explicit human selection before building).
- **Modern web UI:** Real-time SSE updates, interactive DAG/workflow canvas, Obsidian graph & note viewer, live session/token/cost telemetry, side-by-side preview & diff panel, and `⌘K` command palette.

### Non-Goals (MVP)
- Multi-user SaaS hosting, cloud auth, billing, or team RBAC (Loom is local-first for a single operator).
- Direct paid LLM API runtime as the primary executor (CLI-based is the MVP choice; adapter interface keeps API-native possible later).
- Requiring Obsidian plugins to function (plain local folder + markdown frontmatter is the baseline).
- Autonomous production deploys or destructive system operations without explicit human approval.

### Anti-Goals (Would make Loom a failure even if it technically works)
- Spawning a full CLI agent just to flip a status field, validate a file exists, or route an obvious transition.
- Dumping entire repo docs / instruction manuals into every prompt instead of compact Context Packets.
- Producing visually identical, flat, generic "AI dashboard" UIs across different design briefs.
- Storing live machine state/queues inside markdown files where parallel agents can corrupt or race each other.

---

## 3. Constraints

- **Execution model:** CLI-based, reusing logged-in local agent CLIs (`agy`, `claude`, `codex`, `kiro-cli` via a pluggable runner interface).
- **Local-first & zero-infra:** Should run cleanly on macOS/Linux with a single local process (no mandatory Postgres/Docker just to run the orchestrator).
- **Safety:** Agents run with explicit per-role write scopes; destructive commands (`rm -rf`, `git push --force`, `git reset --hard`, `sudo`) are blocked by policy. Non-loopback exposure requires token auth.
- **Parallel safety:** Coding tasks that run in parallel use isolated `git worktree` directories per task/branch.

---

## 4. Approaches Considered

| Approach | Summary | Trade-offs | Verdict |
|---|---|---|---|
| **A. Full CLI-based (Naive)** | Spawn a fresh CLI per stage, communicate via markdown files. | Simple, zero API bill — **but** cold-starts constantly, huge token overhead, rigid polling. | Rejected |
| **B. Full API-native** | Loom calls LLM APIs directly with its own tool runtime. | Lowest raw token cost & prompt caching — **but** requires separate pay-per-token API keys and building a full tool/sandbox runtime. | Deferred (future adapter) |
| **C. Hybrid (API control plane + CLI workers)** | Cheap API model routes/summarizes; CLI executes heavy work. | Strong balance — **but** still requires managing API keys. | Rejected by user preference |
| **D. Smart CLI-based (Selected)** | CLI-only execution powered by a **0-token Go state engine (SQLite)**, **Obsidian atomic-note context packer**, **persistent session resume**, **batched stages**, and **CLI model tiering**. | Zero extra API bill, dramatically fewer & smaller CLI calls, native Obsidian synergy. Slight complexity managing CLI session IDs and runner differences. | **Selected** |

---

## 5. System Architecture

```mermaid
flowchart TB
    UI["Modern Web UI (React + TS + Vite + Tailwind)\nDAG Canvas · Variant Explorer · Vault Graph · Live Runs"]
    SSE["SSE Stream + REST API (Local Loopback)"]
    Core["Loom Core Daemon (Go)"]
    Rule["0-Token Rule & DAG Engine\n(Routing, Gate Checks, Retry, Escalation)"]
    Packer["Context Packer\n(YAML Frontmatter Index + 1-Hop Wikilinks)"]
    DB[("SQLite\n(State, Queue, DAG, Sessions, Runs, Token Ledger)")]
    Vault[("Obsidian Vault\n(Atomic Notes, Decisions, Research, Briefs)")]
    Pool["CLI Runner Adapter & Session Pool\n(agy · claude · codex · kiro-cli)"]
    WT["Git Worktrees\n(Isolated Parallel Execution)"]

    UI <--> SSE
    SSE <--> Core
    Core --> Rule
    Core --> Packer
    Rule <--> DB
    Packer <--> Vault
    Core --> Pool
    Pool --> WT
    Pool -.->|writes artifacts| Vault
```

### 5.1 Core Components (My architectural calls)
- **Backend / Daemon:** **Go** (single fast binary, great subprocess/PTY/signal management, native concurrency, easy embedded static assets, SQLite via `modernc.org/sqlite` or `mattn/go-sqlite3`).
- **Frontend / Workbench:** **React + TypeScript + Vite + Tailwind CSS** (modern, rich component ecosystem for interactive DAG canvases like React Flow / XYFlow, Framer Motion for subtle purposeful motion, interactive HTML/iframe sandboxes, `cmdk` for `⌘K` palette, and force-graph/graph view for Obsidian notes).
- **State vs. Knowledge Split:**
  - **SQLite (`~/.loom/loom.db` or `<workspace>/.loom/loom.db`):** *source of truth* for missions, tasks, DAG edges, stage status, locks, CLI session IDs, run logs, escalation queue, and token/run telemetry.
  - **Obsidian Vault (`<workspace>/vault/` or user-pointed existing vault path):** *source of truth* for human knowledge & artifacts — organized as atomic markdown files with YAML frontmatter:
    ```yaml
    ---
    id: NOTE-014
    type: research | decision | spec | brief | report | draft | critique
    mission: MSN-003
    status: draft | review | approved | archived
    summary: "One-line distillation for the Context Packer (<= 160 chars)."
    links: ["[[DEC-002]]", "[[SRC-007]]"]
    tags: [market-research, pricing]
    ---
    ```
  - **File Watcher (`fsnotify`):** Watches the Obsidian Vault so manual edits by the user in Obsidian immediately refresh the frontmatter index and reflect in the Loom UI.

### 5.2 Five Token-Efficiency Mechanisms
1. **0-Token Rule Engine:** Transitions that can be decided deterministically (file exists, frontmatter valid, test/lint exit code `0`, required sections present, DAG dependency satisfied) never invoke a CLI agent.
2. **Obsidian 1-Hop Context Packer:** Before every CLI run, Loom assembles a compact **Context Packet** (target ≤ 2–4 KB):
   - Role & strict output contract (10–15 lines, not a 4-page handbook).
   - Current task objective & acceptance criteria.
   - `summary` lines + relevant excerpts of **linked (`depth=1`) Obsidian notes** only.
   - Exact target file paths to read/write.
3. **Persistent Session Resume:** Each `(mission, role)` stores its `cli_session_id` in SQLite. When the runner supports resuming a session (e.g., flag `--resume` / `--session` / runner-specific equivalent), Loom continues the warm session rather than cold-starting. Sessions automatically compact/rotate when turn count or context threshold is exceeded, writing a fresh `summary` back to Obsidian.
4. **Batched Stages (Fewer Hops):** Avoid naive 10–13 sequential calls per item. Related steps coalesce into single high-value runs (e.g., *Plan + Research Brief + Decision Note* in 1 run; *Implement + Self-Check* before an independent verifier).
5. **CLI Model Tiering:** Each Domain Pack maps step roles to runner tiers (`fast` for summarization/indexing/triage/formatting, `standard` for execution/writing, `deep` for architecture/critique/independent verification).

### 5.3 Non-Slop, Interactive & Varied Design Pipeline
Instead of relying solely on a negative filter (`antislop`), Loom introduces a **positive style exploration system**:
- **Style Dials** (stored in the mission's Design Brief note in Obsidian):
  - `energy`: `calm` ↔ `expressive`
  - `density`: `airy` ↔ `compact`
  - `motion`: `still` ↔ `tactile`
  - `typography`: `editorial` | `geometric` | `humanist` | `mono-tech`
  - `palette_mode`: `monochrome-accent` | `warm-paper` | `high-contrast` | `dark-studio` | `vivid-brand`
- **Variant Explorer (Mandatory for `ui-ux-design` & UI tasks in `software-engineering`):**
  - Instead of generating one safe screen, the design agent generates **2–3 genuinely distinct interactive HTML/CSS/JS direction cards** (different typography, layout geometry, color mood, and micro-interactions — sharing the same content).
  - Loom's web UI renders them **side-by-side at real viewports (mobile / tablet / desktop)** with interactive states (hover, tabs, modal, empty/loading/error) and lets the user **pick, mix tokens, or adjust dials** in one click before downstream coding proceeds.
- **Anti-Slop Guardrail (secondary check):** Runs *after* direction is chosen to catch real defects (contrast WCAG AA, overflow, dead buttons, generic filler copy, inconsistent spacing) without flattening the chosen aesthetic.

### 5.4 Modern Web UI (Workbench Views)
1. **Mission Canvas (Home / Workflow View):** Interactive node-and-edge DAG showing live status, active CLI sessions, skipped 0-token gates, and human checkpoints (`Needs You`). Clicking a node opens its compact Context Packet, artifacts, and live output stream.
2. **Variant Explorer (Design Studio):** Side-by-side interactive preview frames for design directions, viewport switcher (360 / 768 / 1280 / fluid), Style Dials inspector, and one-click Approve / Request Mix.
3. **Obsidian Vault & Knowledge Graph:** Force-directed note graph colored by `type` (`research`, `decision`, `spec`, `brief`, `report`), live markdown reader/editor synced with the vault folder, and backlinks/1-hop context preview ("what the agent actually saw").
4. **Runs & Efficiency Telemetry:** Live streaming terminal/event feed (via SSE), **tokens/credits saved vs. naive cold-start estimate**, run duration, session reuse rate, and model tier breakdown per mission/pack.
5. **Command Palette (`⌘K`) & Mission Composer:** Quick-launch new mission by picking a Domain Pack, linking existing Obsidian notes as input context, and setting autonomy level (`full`, `checkpoint-design`, `guided`).

---

## 6. MVP Domain Packs (Declarative Manifests)

Each pack is a folder `packs/<pack-id>/` with `pack.yaml`, compact role prompts (`roles/*.md`), and optional starter templates/gates.

| Pack ID | Stages (DAG) | Key Parallelism / Gates | Primary Obsidian Outputs |
|---|---|---|---|
| `software-engineering` | `plan` → `design_variants` (if UI) → `build` → `verify` → `done` | `backend` & `frontend` build in parallel via **git worktrees**; 0-token `lint`/`test` gate before independent `verify` | `spec`, `decision`, `design-brief`, `qa-report` |
| `ui-ux-design` | `brief` → `variants` (2–3 distinct interactive directions) → `human_pick` → `prototype` → `critique` → `done` | Human checkpoint on **Variant Explorer**; automated contrast/responsive check + critique note | `design-brief`, `variant-notes`, `tokens`, `critique` |
| `research-writing` | `scope` → `gather` (parallel sources) → `outline` → `draft` → `fact_check` → `polish` → `done` | Multiple research agents gather atomic source notes in parallel; 0-token link/citation check | `source`, `research`, `outline`, `draft`, `final-article` |
| `market-research` | `questions` → `signal_sweep` (parallel: competitors, pricing, audience) → `synthesis_matrix` → `report` → `done` | Parallel sweep workers write atomic notes; final output includes executive brief + interactive HTML report | `signal`, `competitor`, `matrix`, `market-report` |

### Escalation Policy (Minimal interruptions)
Only interrupt the user (`Needs You` in UI) when:
- **Design pick required** (`ui-ux-design` / UI tasks in `software-engineering` when `checkpoint-design` is enabled).
- **Destructive / irreversible action** (deploy, delete, real-data migration, force push).
- **Missing external secret/credential/paid access**.
- **Ambiguous high-impact business decision** or **repeated non-progress** (default: 2–3 failed runs with zero diff/artifact change).

---

## 7. Directory Structure (Proposed)

```text
loom/
├── cmd/loom/                 # Go daemon entrypoint
├── internal/
│   ├── core/                 # Mission lifecycle, scheduler loop, escalation
│   ├── dag/                  # Declarative DAG loader & 0-token rule engine
│   ├── store/                # SQLite schema, migrations, session & telemetry store
│   ├── vault/                # Obsidian frontmatter indexer, 1-hop context packer, fsnotify watcher
│   ├── runner/               # Pluggable CLI runner adapters (agy, claude, codex, kiro) + session pool
│   ├── worktree/             # Git worktree isolation & safe merge helpers
│   ├── pack/                 # Domain pack manifest loader & validator
│   └── api/                  # REST + SSE handlers, static asset serving, token auth
├── packs/
│   ├── software-engineering/
│   ├── ui-ux-design/
│   ├── research-writing/
│   └── market-research/
├── web/                      # Modern React + TS + Vite + Tailwind workbench UI
└── docs/
    └── superpowers/specs/    # Design docs
```

---

## 8. What's Left to the Builder (Implementation Details)
- Exact CLI flag mapping for session resume / model selection per runner (`agy`, `claude`, `codex`, `kiro-cli`) verified against the installed binaries on this machine.
- SQLite driver choice (pure-Go `modernc.org/sqlite` recommended to avoid CGO friction).
- Exact visual theme and typography tokens for Loom's own workbench UI (should itself showcase non-slop, crisp, modern interactive craft with light & dark modes).
- Token/cost estimation fallback when a CLI runner does not emit exact token counts in stdout JSON.
