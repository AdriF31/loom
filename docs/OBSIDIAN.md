# Loom — Obsidian Vault & Context Packer Spec

**Version:** 0.1.0  
**Date:** 2026-12-24

Obsidian is Loom's **human-readable Shared Memory & Knowledge Graph**. It works with **plain markdown files on disk** — zero required Obsidian plugins. Users can point Loom at any existing vault or use the built-in `./vault/` directory.

---

## 1. Vault Folder Structure
```text
vault/
├── 00-inbox/          # Quick user captures & raw inputs
├── 10-missions/       # One index note per mission (links to all outputs)
├── 20-research/       # Atomic research, source, competitor, signal notes
├── 30-design/         # Design briefs, Style Dials, variant notes, critiques
├── 40-specs/          # Product specs, API contracts, outlines, matrices
├── 50-decisions/      # Decisions & trade-off records
└── 90-templates/      # Atomic note templates per pack
```

## 2. Atomic Note Frontmatter Schema
Every note indexed by Loom uses compact YAML frontmatter:

```yaml
---
id: RES-012
type: research          # research | source | competitor | signal | spec | brief | decision | draft | report | critique
mission: MSN-003
status: draft           # draft | review | approved | archived
summary: "Pricing benchmarks across 5 local-first AI orchestrators ($0–$29/mo)."
links:
  - "[[MSN-003]]"
  - "[[CMP-004]]"
tags: [market-research, pricing]
updated: 2026-12-24
---
```

- **`summary`** is mandatory for Context Packer efficiency (≤ 160 chars). It lets Loom include a note's core finding in ~30 tokens instead of ~1,500 tokens.
- **`links`** uses standard Obsidian `[[wikilinks]]`, so Obsidian's native Graph View and Loom's Graph View stay 100% in sync.

## 3. 1-Hop Context Packer Algorithm
Before starting any CLI run for `task`:
1. Start from the task's **seed notes** (declared in `pack.yaml` or mission input).
2. Traverse **`depth=1` outgoing and incoming `[[wikilinks]]`** in `notes_index`.
3. Assemble a deterministic **Context Packet** (Markdown, target budget **≤ 4 KB**):
   ```markdown
   # Task: <node_id> (<role>)
   Mission: <MSN-ID> — <one-line goal>

   ## Role Contract
   <compact role prompt, ~15 lines>

   ## Linked Context (1-Hop)
   - [[DEC-002]] (decision): Chose pure-Go SQLite over Postgres for zero-infra local daemon.
   - [[CMP-004]] (competitor): Pricing benchmarks across 5 tools.

   ## Target Files
   - Read: vault/40-specs/MSN-003-scope.md
   - Write: vault/20-research/RES-012-pricing.md

   ## Done Criteria
   <explicit gate checklist>
   ```
4. Record `packet_bytes` and `est_tokens_in` on the `runs` table in SQLite.
5. **Never** instruct the agent to "read the entire repo / all docs". The Context Packet gives exact target paths.

## 4. Two-Way Sync Rules
- **Loom → Obsidian:** Agents write atomic notes with valid frontmatter; post-gate validates frontmatter at **0 tokens**.
- **Obsidian → Loom:** `fsnotify` watches `vault/` (debounced 250 ms). If you edit a note in Obsidian, Loom re-parses its frontmatter, updates `notes_index` in SQLite, and pushes a `note_updated` event over SSE to the web UI.
- **No Lock Conflicts:** Machine state (task status, queue, session IDs, attempt counts) lives **only** in SQLite — never in Obsidian notes.
