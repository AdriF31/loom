# Loom — Design System & UX Direction

**Version:** 0.1.0  
**Date:** 2026-12-24

---

## 1. Design Philosophy: Positive Variety, Not Just Negative Filtering
Treating `anti-slop` as a single rigid constraint (`ENERGY 1 / RHYTHM 2 / MOTION 1`) makes both the workbench and generated UIs feel flat and identical.

Loom flips the order:
1. **Pick a distinct creative direction first** using **Style Dials** and **Variant Explorer**.
2. **Apply anti-slop guardrails second** to eliminate defects (poor contrast, dead interactions, filler copy, broken mobile reflow) *without* flattening the chosen personality.

---

## 2. Loom's Own Workbench Aesthetic
Loom itself should feel like a **precision creative studio** — crisp, calm, tactile, and alive without visual noise.

- **Default Dial:** `energy: balanced` · `density: comfortable` · `motion: tactile` · `typography: geometric-editorial` · `palette_mode: dark-studio` (with full Light theme support).
- **Color Tokens (Semantic CSS Variables):**
  - Dark Studio (default):
    - `--bg`: `#0B0D12` (deep obsidian-slate)
    - `--surface`: `#131722` (elevated panel)
    - `--surface-2`: `#1A2030` (hover / nested control)
    - `--border`: `rgba(255,255,255,0.08)`
    - `--text`: `#F1F5F9` / `--text-muted`: `#94A3B8`
    - `--accent`: `#7C5CFC` (studio violet — active node, primary action)
    - `--signal-ok`: `#22C55E` (0-token pass / done)
    - `--signal-run`: `#38BDF8` (CLI running / live stream)
    - `--signal-warn`: `#F59E0B` (needs human pick / escalated)
    - `--signal-err`: `#F43F5E` (failed / blocked)
  - Light Studio:
    - `--bg`: `#F8F9FC`, `--surface`: `#FFFFFF`, `--surface-2`: `#F1F4F9`, `--border`: `#E2E8F0`, `--text`: `#0F172A`, `--text-muted`: `#475569`, `--accent`: `#5B3DF5` (meets WCAG AA contrast).
- **Typography:**
  - Display / Headings: **Space Grotesk** or **Plus Jakarta Sans** (tight tracking `-0.02em`)
  - Body / UI: **Inter**
  - IDs / Code / Tokens / Diffs: **JetBrains Mono** (`tabular-nums` for metrics & timers)
- **Motion (Respects `prefers-reduced-motion`):**
  - Subtle spring transitions on drawers, active tab indicators, and DAG edge pulses when a CLI session is actively streaming (`180–260ms`, `cubic-bezier(0.22, 1, 0.36, 1)`).
  - Never animate idle cards continuously.

---

## 3. Core Workbench Views

### 3.1 Mission Canvas (Home View)
- **Hero bar:** Mission switcher, Domain Pack badge, live status pill, **0-token savings badge** (e.g., `62% rule-handled`), and `⌘K` search/launch trigger.
- **Interactive DAG Canvas (React Flow / XYFlow):**
  - Nodes represent tasks with live status ring, role icon, runner badge (`agy`/`claude`/`codex`), and session badge (`resumed` vs `cold`).
  - Edges animate softly only when data/artifacts flow downstream.
  - **0-token gate nodes** render as compact diamond/pill markers so users visually see where LLM calls were *skipped*.
  - Clicking any node opens a **right-side Inspector Drawer** with tabs: *Live Output*, *Context Packet (what the agent saw)*, *Artifacts*, and *Session*.

### 3.2 Variant Explorer & Style Dials (Non-Slop Design Studio)
Used by `ui-ux-design` missions and UI tasks inside `software-engineering`.
- Displays **2–3 distinct interactive HTML/CSS/JS variants** side-by-side in sandboxed iframes (`sandbox="allow-scripts"`).
- **Viewport Switcher:** `360px` (Mobile), `768px` (Tablet), `1280px` (Desktop), `Fluid`, and `Compare All`.
- **Style Dials Panel** (tunable metadata written into the mission's Design Brief note in Obsidian):
  | Dial | Options / Range |
  |---|---|
  | `energy` | `calm` · `balanced` · `expressive` |
  | `density` | `airy` · `comfortable` · `compact` |
  | `motion` | `still` · `subtle` · `tactile` |
  | `typography` | `editorial` · `geometric` · `humanist` · `mono-tech` |
  | `palette_mode` | `monochrome-accent` · `warm-paper` · `high-contrast` · `dark-studio` · `vivid-brand` |
- **Actions on the Explorer:** `Pick Variant`, `Mix Tokens` (e.g. layout A + palette B), or `Regenerate with Adjusted Dials` (sends delta only — saves tokens!).

### 3.3 Obsidian Vault & Knowledge Graph
- Left: atomic note tree grouped by vault folder + tag/type filter pills.
- Center: **Interactive Force-Directed Graph** colored by `type` (`research`, `decision`, `spec`, `brief`, `report`, `draft`, `critique`). Clicking a node highlights its 1-hop neighborhood — the exact slice the Context Packer sends to agents.
- Right: Markdown reader/editor synced directly to disk via `fsnotify`, plus a **Backlinks & Summary** card.

### 3.4 Runs & Efficiency Telemetry
- Summary KPI cards (`CLI Runs`, `Resumed Sessions %`, `0-Token Transitions %`, `Median Context Packet KB`).
- Per-run table filterable by Mission, Pack, Role, Runner, Model Tier, and Resumed status.
- Live SSE terminal/event stream with search and structured tool-call folding.

### 3.5 Command Palette (`⌘K`)
- Instant keyboard launcher for: *New Mission (pick pack)*, *Switch Mission*, *Jump to Obsidian Note*, *Approve Pending Variant*, *Pause / Resume Scheduler*.
