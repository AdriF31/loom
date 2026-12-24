# AGENTS.md — Loom

Compact operating rules for AI agents working on Loom. Keep this file short and high-signal so agents do not waste tokens re-reading prose.

## Core Principles
1. **Docs before code.** Follow `docs/PRD.md`, `docs/ARCHITECTURE.md`, `docs/ENGINEERING_RULES.md`, and `docs/PACKS.md` before implementing modules.
2. **Role-scoped skills.** Skills live in `skills/<id>/SKILL.md` and are mapped per role in `docs/SKILLS.md` + `pack.yaml`. Load only the skills assigned to the executing role & stage.
3. **State vs. Knowledge split.** Live machine state/queues/sessions belong in **SQLite** (`internal/store/`). Human-readable knowledge, specs, research, briefs, and decisions belong in **Obsidian Vault** (`vault/`). Never use markdown tables as a parallel queue.
3. **0-token first.** Any deterministic check (file exists, frontmatter valid, schema valid, test/lint exit code, DAG transition) belongs in Go code (`internal/dag/`), never in an LLM call.
4. **Compact Context Packets.** Pack only the role contract, task objective, target paths, and 1-hop linked Obsidian note summaries. Target ≤ 4 KB per invocation.
5. **Non-slop, expressive design.** UI work must support **Style Dials** and **Variant Explorer** (2–3 distinct directions). Never flatten distinct briefs into one template.
6. **Layering:**
   - Go daemon: `api → core → (dag, vault, runner, worktree, store, pack)`
   - Web UI: `routes/views → features → shared`
7. **Safety:** Block destructive commands (`rm -rf`, `git push --force`, `git reset --hard`, `sudo`). Bind HTTP to `127.0.0.1` by default; require token auth for non-loopback.
8. **Verify before claiming done.** Run tests/build commands and paste concise output as evidence.
