# Loom — Product Requirements Document (PRD)

**Version:** 0.1.0 (MVP)  
**Date:** 2026-12-24  
**Owner:** Project Owner  
**Status:** Draft for Review

---

## 1. Problem Statement
Traditional CLI-based multi-agent setups suffer from four recurring issues:
1. **High token burn & slow throughput** from cold-starting a new CLI process on every micro-step, re-reading large markdown instruction files, and using an LLM for trivial routing/state updates.
2. **Rigid, homogenous ("slop") design output** because negative filters (`anti-slop`) remove defects without driving varied, expressive, interactive visual direction.
3. **Dated operator UI** that relies on slow polling and flat lists rather than interactive workflow graphs, design previews, and knowledge-graph inspection.
4. **Software-only gravity** where non-coding domains (research, writing, market analysis, UI/UX studio) feel bolted onto a Go + SvelteKit template.

## 2. Product Vision
**Loom** is a local-first, CLI-powered autonomous agent workbench that orchestrates multi-domain missions across **software engineering, UI/UX design, research/writing, and market research** — reusing existing logged-in agent CLIs while cutting wasted tokens through deterministic orchestration and Obsidian-backed selective memory.

## 3. Target User & Personas
- **Primary User (MVP):** Solo builder / operator / researcher running Loom locally on macOS or Linux who already has one or more agent CLIs logged in (`agy`, `claude`, `codex`, `kiro-cli`) and optionally uses Obsidian as their knowledge base.
- **Jobs to Be Done:**
  - Launch a goal in one click across software, design, research, or market analysis.
  - Review and steer only when high-value human judgment is needed (design direction pick, destructive action, missing secret, repeated failure).
  - Inspect why an agent made a choice, what exact context it saw, and how many tokens/runs were saved.
  - Browse and edit shared project knowledge directly in Obsidian without breaking the orchestrator.

## 4. MVP Scope (P0 Features)

| ID | Feature | Description | Acceptance Criteria |
|---|---|---|---|
| **F1** | **Go Core Daemon + SQLite Store** | Single local daemon managing missions, DAG tasks, runs, session IDs, escalations, and telemetry in SQLite. | Starts cleanly with zero external DB/Docker; survives restart with mission state intact. |
| **F2** | **0-Token DAG & Rule Engine** | Executes declarative DAG workflows (`pack.yaml`) with deterministic gates (file exists, frontmatter schema, shell exit code, regex/link checks). | Deterministic transitions trigger 0 CLI invocations; verified by unit tests with fake runner. |
| **F3** | **Obsidian Vault Integration** | Indexes YAML frontmatter + `[[wikilinks]]`, watches changes via `fsnotify`, and builds compact 1-hop **Context Packets** (≤ 4 KB target). | Editing a note in Obsidian updates the index & UI graph within 1s; no Obsidian plugin required. |
| **F4** | **Pluggable CLI Runner & Session Pool** | Adapter interface for `agy`, `claude`, `codex`, `kiro-cli` supporting model tiering (`fast`/`standard`/`deep`) and persistent session resume when supported by the CLI. | Runs end-to-end against a fake CLI runner in tests and at least 1 real installed CLI locally. |
| **F5** | **4 Declarative Domain Packs** | `software-engineering`, `ui-ux-design`, `research-writing`, `market-research` manifests + compact role prompts + vault templates. | Each pack passes manifest validation and executes a full dry-run DAG. |
| **F6** | **Variant Explorer & Style Dials** | For UI/UX missions (and UI tasks in SWE), generates 2–3 distinct interactive HTML/CSS/JS directions with tunable dials (`energy`, `density`, `motion`, `typography`, `palette_mode`). | Operator can preview at 360/768/1280 px, interact with states, and pick/mix before downstream build starts. |
| **F7** | **Git Worktree Parallelism** | Runs independent coding tasks concurrently in isolated git worktrees to prevent branch/file collisions. | Two parallel build tasks edit separate worktrees cleanly and surface merge/diff status in UI. |
| **F8** | **Modern Web Workbench UI** | React + TS + Vite + Tailwind app with SSE real-time updates: Mission DAG Canvas, Variant Explorer, Obsidian Graph & Note Viewer, Efficiency Telemetry, `⌘K` Command Palette. | Live run events stream in < 500 ms without page reload; light & dark themes; responsive down to mobile. |

## 5. Out of Scope (MVP)
- Multi-user accounts, cloud hosting, billing, RBAC.
- Direct pay-per-token API-native runner (future adapter).
- Mandatory Obsidian plugins (community plugins may be optional later).
- Fully unattended production deployments.
- Telegram/Email notification adapters (can be added post-MVP as event subscribers).

## 6. Success Metrics
| Metric | Target (MVP) | How Measured |
|---|---|---|
| **CLI calls per mission** | ≥ 40% fewer calls vs. naive sequential CLI pipelines | Run count telemetry per completed mission in SQLite |
| **Context Packet size** | Median ≤ 4 KB per CLI invocation | Measured byte/estimated-token length stored on every run |
| **0-token gate ratio** | ≥ 50% of transitions handled by deterministic rules | `rule_transitions / total_transitions` in telemetry view |
| **Session reuse rate** | ≥ 35% of eligible sequential steps resume an existing session | `resumed_runs / eligible_runs` per runner supporting resume |
| **Design variety** | 100% of UI tasks present ≥ 2 structurally distinct variants before build | Variant metadata & distinct dial fingerprints recorded on `ui-ux-design` runs |

## 7. Milestones
1. **M1 — Foundation:** Go daemon, SQLite schema, DAG loader, 0-token rule engine, Obsidian indexer + Context Packer, fake CLI runner tests.
2. **M2 — Execution & Packs:** Real CLI runner adapter (resume + tiering), git worktree helper, all 4 Domain Pack manifests & compact role prompts.
3. **M3 — Workbench UI:** React/TS/Vite/Tailwind app, SSE stream, interactive DAG Canvas, Variant Explorer + Style Dials, Obsidian Graph & Note Viewer, Telemetry & `⌘K` palette.
4. **M4 — End-to-End Validation:** Complete 1 real small mission on each of the 4 packs and capture efficiency metrics.
