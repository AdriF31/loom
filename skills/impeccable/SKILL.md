---
id: impeccable
title: Impeccable Design Suite (Stage-Routed)
packs: [ui-ux-design, software-engineering]
roles: [strategist, designer, frontend, critic, verifier]
stages: [brief, design_variants, variants, prototype, build, critique, verify]
router_tokens: 280
target_est_tokens: 9000
when: ui_present
source: ~/.gemini/config/skills/impeccable
---

# Impeccable — Stage-Routed UI/UX Skill

Single source of truth for UI/UX direction, prototyping, tokens, motion, critique, and audit.

> **Token guard:** Load **at most 1–2 files** from `<impeccable-base>/reference/` per run (files average 10–23 KB). Never load the full `reference/` folder.

## Stage → Playbook Routing (Max 2 Files / Run)

| Role / Stage | Read Only (under `~/.gemini/config/skills/impeccable/reference/`) |
|---|---|
| `strategist` · `brief` | `shape.md` (add `init.md` only if no brief exists yet) |
| `designer` · `variants` / `design_variants` | `new-work-world.md`, `generate.md` |
| `designer` / `frontend` · `prototype` / `build` | `craft-floor.md` + **1** task playbook (`new-work.md` OR `extract.md` OR `animate.md` OR `harden.md`) |
| `critic` · `critique` | `critique.md`, `critique-rubric.md` |
| `verifier` · `verify` | `audit.md`, `adapt.md` |

## Mode & Loom Integration
- Declare surface mode in the Obsidian Design Brief: `Persuade` · `Operate` · `Read` · `Experience`.
- On `variants` / `design_variants`, produce **2–3 distinct interactive directions** for Variant Explorer before downstream build.
- Keep `caveman` for chat output; write full prose inside Obsidian Design Briefs, critiques, and code.
