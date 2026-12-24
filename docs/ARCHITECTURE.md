# Loom — System Architecture

**Version:** 0.2.0  
**Date:** 2026-12-24

---

## 1. High-Level Architecture

```mermaid
flowchart TB
    subgraph Client["Web Workbench (React + TS + Vite + Tailwind)"]
        DAGView["Mission Canvas (DAG + Node Inspector)"]
        FlowView["Agent Relay Map (Handoffs + Q&A)"]
        VarView["Variant Explorer & Style Dials"]
        VaultView["Obsidian Graph & Markdown Reader"]
        OutView["Outputs (Folders, Before/After Compare, Review Bar)"]
        TelView["Telemetry (Tokens, Tool Calls, Decisions)"]
        Cmd["⌘K Command Palette"]
    end

    subgraph Daemon["Loom Core Daemon (Go, single binary)"]
        API["REST + SSE Server (127.0.0.1:7878)"]
        Core["Scheduler, Projects, Backlog, Ask Router & Escalations"]
        DAG["0-Token DAG & Rule Engine"]
        Packer["Obsidian Context Packer (≤4 KB, 1-hop)"]
        Pool["CLI Runner Registry (kiro / claude / agy / fake) + Idle Watchdog"]
        WT["Git Worktree Manager"]
        PackLoader["Domain Pack Loader"]
    end

    subgraph Storage["Local Persistence"]
        SQLite[("SQLite\n(Projects, Missions, DAG, Sessions, Runs, Q&A)")]
        Vault[("Project Vault\n(~/loom-projects/<slug>/vault/)")]
        Repo[("Target Project Git Repo\n(Worktrees)")]
    end

    Client <-->|"REST + SSE (<500ms)"| API
    API <--> Core
    Core --> DAG
    Core --> Packer
    Core --> Pool
    Core --> PackLoader
    DAG <--> SQLite
    Core <--> SQLite
    Packer <--> Vault
    Pool --> WT
    WT <--> Repo
    Pool -.->|"writes artifacts & FigCraft MCP"| Vault
```

## 2. Core Architectural Boundaries

### 2.1 Go Daemon (`internal/`)
One-way dependency flow: `api → core → (dag, vault, runner, worktree, store, pack)`.

- **`internal/store`:** Pure-Go SQLite (`modernc.org/sqlite`). Owns migrations and queries for `projects`, `missions`, `tasks`, `edges`, `sessions`, `runs`, `events`, `escalations`, `agent_questions`, and `notes_index`. Includes `RecoverRunningTasks` (called on startup in `cmd/loom/main.go` to recover orphaned `running` tasks after daemon restarts).
- **`internal/pack`:** Loads and validates declarative `packs/<id>/pack.yaml`, role prompts (`roles/*.md`), conditional skill selection (`SkillsForAttempt` skips `when: bugfix` on `attempt_count == 0`), and cross-agent skill path resolution (`.kiro/skills`, `.claude/skills`, `.agents/skills`).
- **`internal/dag`:** Evaluates task readiness and runs **0-token deterministic gates** (`file_exists`, `frontmatter_valid`, `sections_valid`, `wikilinks_valid`, `min_variants` recursively counting `.html` & `.png` under `writes`, `distinct_variants` clustering normalized layout fingerprints so recolored clones do not pass, `critique_fixes` verifying every critique FAIL is addressed in the polish report, `cmd_exit_zero` with destructive-command blocklist).
- **`internal/vault`:** Parses YAML frontmatter and `[[wikilinks]]`, maintains `notes_index`, and compiles compact **Context Packets** (≤ 4 KB target) expanding `{{mission}}`, adding template pointers, explicit file/directory **Output Contract** (0-token reminder to persist artifacts to disk), frontmatter reminders, approved direction/Style Dials, previous gate error context, and the `LOOM_ASK:` directive.
- **`internal/runner`:**
  - `registry.go`: Dynamic runner registry (`kiro`, `claude`, `agy`, `fake`) supporting live hot-swap via `POST /api/runners/switch`.
  - `runner.go`: Executes CLI subprocesses in their own process group (`Setpgid: true`) with **`DefaultIdleTimeout = 3m`** atomic activity watchdog so lingering MCP stdio child processes (such as `figcraft-cli mcp --headless`) are cleanly terminated after work finishes.
- **`internal/worktree`:** Creates isolated git worktrees under `<workspace>/.loom/worktrees/<mission>-<task>` for parallel code-writing tasks.
- **`internal/core`:**
  - `core.go`: Autopilot scheduler loop, 1× auto-retry on post-gate failure, parallel ready-node execution, deterministic auto-pick of `human_pick` when `autonomy == "full"` (commits first exported variant + brief Style Dials as a resolved escalation), and `ResolveEscalation` (**supports `changes:<feedback>`** to write `REVIEW-<mission>.md`, re-queue `polish`, and re-open `human_signoff`).
  - `projects.go`: Creates projects under `~/loom-projects/<slug>/` (1 project = 1 preset), auto-launches initial mission from `description` + `goal`, and enforces safe `DeleteProject` (`remove` vs `purge` with exact `confirm_name` check).
  - `scaffold.go`: Non-destructive `EnsureProjectScaffold` & `SyncAllProjects` creating `README.md`, `AGENTS.md`, `vault/90-templates/*.md`, `docs/user/`, skill symlinks, and FigCraft MCP configs.
  - `figcraft.go`: Auto-detects `figcraft-cli` and writes headless MCP configs strictly scoped to `<project>/vault/30-design/` into `.kiro/settings/mcp.json`, `.mcp.json`, and `.gemini/mcp_config.json`.
  - `backlog.go`: 0-token backlog parser, `PlanProjectBacklog`, and `LaunchBacklogMissions`.
  - `ask.go`: **Structured Ask Protocol** (`max_hops = 1`, `LOOM_ASK:` JSON parser, 0-token router, records `DEC-ASK-*.md` in `vault/50-decisions/`, escalates `MAX_HOPS` on 2nd ask).
- **`internal/api`:** Loopback REST + SSE server (`127.0.0.1:7878` default; token auth required for non-loopback) serving `web/dist` with SPA fallback (rejecting unknown `/api/*` with `404`), `X-Loom: 1` CSRF guard, `http.ServeContent` for variants (no `301` redirect), cache-busted `?v=<mtime>` URLs, and CSP `'self'` for relative images.

### 2.2 SQLite Core Schema

| Table | Key Columns | Purpose |
|---|---|---|
| `projects` | `id`, `name`, `slug`, `pack_id`, `autonomy`, `root_path`, `description`, `goal` | Top-level project workspace under `~/loom-projects/<slug>/` |
| `missions` | `id`, `project_id`, `title`, `pack_id`, `goal`, `autonomy`, `status`, `workspace_path`, `vault_path` | Mission instance tied to a project & Domain Pack |
| `tasks` | `id`, `mission_id`, `node_id`, `role`, `kind`, `tier`, `status`, `attempt_count`, `last_error` | Individual DAG node instance |
| `edges` | `mission_id`, `from_node`, `to_node` | Dependency graph edges (allows parallel branches) |
| `sessions` | `id`, `mission_id`, `role`, `runner_kind`, `cli_session_id`, `turn_count`, `status` | Persistent session resume state |
| `runs` | `id`, `task_id`, `session_id`, `runner_kind`, `model_tier`, `resumed`, `packet_bytes`, `est_tokens_in`, `est_tokens_out`, `duration_ms`, `exit_code`, `status`, `skills_used`, `summary` | Execution & token efficiency telemetry |
| `events` | `id`, `mission_id`, `task_id`, `run_id`, `kind`, `payload_json`, `created_at` | Append-only feed for SSE streaming (incl. timestamped `tool_call` events) |
| `escalations` | `id`, `mission_id`, `task_id`, `code`, `prompt`, `status`, `resolution`, `resolved_at` | Human-in-the-loop checkpoints (`human_pick`, `human_signoff`, `MAX_HOPS`) |
| `agent_questions` | `id`, `mission_id`, `task_id`, `from_role`, `to_role`, `question`, `answer`, `status` | Structured Ask Protocol Q&A audit trail |
| `notes_index` | `path`, `note_id`, `type`, `mission_id`, `status`, `summary`, `links_json`, `tags_json`, `mtime` | Fast frontmatter mirror of the project Vault |

## 3. Execution Lifecycle (One Task)
1. Scheduler checks `tasks` with status `pending` whose incoming `edges` are `done` or `skipped`.
2. **0-token gates run first** (pre-checks or post-checks).
3. If an LLM run is required:
   - `vault.BuildContextPacket()` selects task objective, role prompt, target paths, template pointer, skills (inlining `source: local` craft-floor bodies, skipping `when: bugfix` on first attempt), committed Surface Mode + Style Dials extracted from the design brief, approved direction, previous error context, and 1-hop linked Obsidian note summaries.
   - Runner executes with session resume (if warm) and the **2-minute idle watchdog** (process-group kill for stuck MCP children).
   - If stdout contains `LOOM_ASK: {...}`, `ask.go` routes it (max 1 hop) and records `DEC-ASK-*.md`.
4. Vault re-indexes; post-gates run (0 tokens) with 1× auto-retry on failure.
5. Checkpoints open escalations (`human_pick` or `human_signoff`). At `human_signoff`, users can **Approve & Complete** or submit **Request Changes** (`changes:<feedback>`), which re-queues `polish` without overwriting baseline files.

## 4. Security & Safety Policy
- Loopback binding (`127.0.0.1`) by default; non-loopback requires `LOOM_TOKEN`.
- Write APIs require `X-Loom: 1` header.
- `figcraft-cli mcp --headless` is strictly confined to `<project>/vault/30-design/` via `--automation-read-root` / `--automation-write-root`.
- `DeleteProject` (`purge`) verifies the resolved directory is strictly inside `projectsDir` and matches `confirm_name` exactly.
- Hard blocklist for destructive commands (`rm -rf`, `git push --force`, `git reset --hard`, `sudo`).
- HTML previews render inside sandboxed `<iframe>` elements.
