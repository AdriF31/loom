# Loom

**Loom** is a local-first, **multi-domain autonomous agent orchestration system** built from scratch. It coordinates teams of CLI-based AI agents across software engineering, UI/UX design, research/writing, and market research — while cutting token waste, enabling interactive non-slop design exploration (powered by `impeccable` + **FigCraft headless MCP**), and providing a modern real-time web workbench.

> **Workspace:** `/Users/dry/Documents/projects/personal/AI-Project/full-otonom-ai-company/loom`  
> **Status:** Implemented & running locally (`http://127.0.0.1:7878`).

## Why Loom?

Loom is engineered around four core principles:

1. **Token efficiency without sacrificing CLI subscriptions** — A 0-token Go DAG/rule engine handles routing and gates, **SQLite** stores live machine state, an **Obsidian Vault** holds atomic memory notes assembled via 1-hop `[[wikilinks]]` Context Packets, **persistent session resume** avoids cold-starts, and **batched stages** cut sequential LLM hops.
2. **Multi-domain from day one** — Four declarative MVP Domain Packs (`software-engineering`, `ui-ux-design`, `research-writing`, `market-research`) run on the exact same core engine. Each project lives under `~/loom-projects/<slug>/` with 1 project = 1 preset, auto-launched initial mission, backlog planning/launch, and safe Remove/Purge.
3. **Non-slop, interactive & varied design** — A **Variant Explorer + Style Dials** flow generates 2–3 genuinely distinct interactive directions via **FigCraft headless MCP** (`figcraft-cli mcp --headless`) + stage-routed **`FauziFerdiansyah/skill-figcraft`** skills (auto-layout, Iconify icons, SVG vectors, `screenshot` check, `figcraft-review`). `polish` preserves the baseline (`design.figcraft` + `*-prototype.html`) and saves **`design-polished.figcraft` + `*-polished.html`** for side-by-side **Before / After** comparison.
4. **Modern real-time web workbench** — React + TypeScript + Vite + Tailwind with SSE live streaming, **Mission Canvas** (DAG + Node Inspector with tool calls by timestamp & estimated tokens), **Agent Relay Map** (`Flow` tab with animated handoffs & Q&A arcs), **Variant Explorer** (fullscreen lightbox + Style Dials), **Vault Graph** (comfortable Markdown reader), **Outputs** (grouped folders, `Pre-polish`/`Polished`/`Critique` badges, **Before / After** compare, inline **`Request Changes` / `Approve & Complete`** review bar), **Telemetry**, and `⌘K` command palette.

## Quick Start

```bash
# 1. Sync public skills (26 skills → .kiro/skills, .agents/skills, .claude/skills)
./scripts/sync-skills.sh

# 2. Build web workbench
cd web && npm install && npm run build && cd ..

# 3. Verify & build Go daemon
go vet ./... && go test -race ./... && go build -o bin/loom ./cmd/loom

# 4. Run daemon (pick runner: kiro | claude | agy | fake; hot-swappable in UI)
./bin/loom --runner kiro --addr 127.0.0.1:7878 --autopilot=true --poll=4s
```

Open `http://127.0.0.1:7878`. You can switch runners (`kiro`, `claude`, `agy`, `fake`) live from the header without restarting the daemon.

## Documentation Map

| Doc | Purpose |
|---|---|
| [docs/PRD.md](docs/PRD.md) | Product requirements, goals, MVP features, acceptance criteria, success metrics |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | System architecture, SQLite schema, Go daemon, Structured Ask, idle watchdog, UI views |
| [docs/DESIGN.md](docs/DESIGN.md) | Loom UI/UX direction, Style Dials, Variant Explorer workflow, design tokens |
| [docs/PACKS.md](docs/PACKS.md) | Declarative Domain Pack format and the 4 MVP packs (including `polish` & `human_signoff`) |
| [docs/OBSIDIAN.md](docs/OBSIDIAN.md) | Obsidian Vault layout, atomic note frontmatter, 1-hop Context Packer spec |
| [docs/EFFICIENCY.md](docs/EFFICIENCY.md) | 5 token-saving mechanisms, session lifecycle, telemetry & benchmark plan |
| [docs/ENGINEERING_RULES.md](docs/ENGINEERING_RULES.md) | Production-ready software engineering standards & 0-token gate matrix |
| [docs/SKILLS.md](docs/SKILLS.md) | Role-scoped skills registry, 26 synced public skills (incl. 8 `figcraft*`), Role × Skill matrix |
| [AGENTS.md](AGENTS.md) | Compact, token-lean operating rules for AI agents working in this repo |

## Folder Layout

```text
loom/
├── cmd/loom/                 # Go daemon entrypoint (calls RecoverRunningTasks on startup)
├── internal/
│   ├── core/                 # Mission lifecycle, scheduler, projects, backlog, scaffold, figcraft, ask protocol
│   ├── dag/                  # Declarative DAG loader & 0-token rule engine
│   ├── store/                # SQLite schema, migrations, sessions, runs, escalations, agent_questions
│   ├── vault/                # Obsidian indexer, 1-hop context packer, fsnotify watcher
│   ├── runner/               # Pluggable CLI runners (agy, claude, kiro, fake), registry & idle timeout watchdog
│   ├── worktree/             # Git worktree isolation & safe merge
│   ├── pack/                 # Domain pack manifest loader & validator
│   └── api/                  # REST + SSE API, static UI serve, loopback/token auth, CSRF guard
├── packs/
│   ├── software-engineering/
│   ├── ui-ux-design/
│   ├── research-writing/
│   └── market-research/
├── skills/                   # 14 role-scoped router/compact SKILL.md entries
├── scripts/sync-skills.sh    # Symlinks 26 public skills into .kiro, .agents, and .claude
├── web/                      # React + TypeScript + Vite + Tailwind workbench UI
└── docs/                     # PRD, architecture, design, packs, Obsidian, efficiency, skills
```
