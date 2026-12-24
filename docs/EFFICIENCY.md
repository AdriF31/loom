# Loom — Token Efficiency Strategy

**Version:** 0.1.0  
**Date:** 2026-12-24

Because Loom runs **CLI-based** agents (`agy`, `claude`, `codex`, `kiro-cli`), it cannot manipulate raw HTTP prompt-cache headers directly. Instead, Loom achieves major token & latency savings through **five architectural levers**:

---

## 1. 0-Token Rule & Gate Engine
Every transition that can be decided by code **never spawns a CLI process**:
- File exists & non-empty (`file_exists`)
- YAML frontmatter schema & `summary` length check (`frontmatter_valid`)
- `[[wikilinks]]` resolve to real notes (`wikilinks_valid`)
- Build / lint / test shell exit code == 0 (`cmd_exit_zero`)
- ≥ 2 variant files + ≥ 2 distinct layout fingerprints (`min_variants:2`, `distinct_variants:2`; normalized 8×16 luminance grid for PNG and CSS layout tokens for HTML, so recolored clones fail)
- Every `❌ FAIL` item in the critique is addressed in the polish report (`critique_fixes`)
- DAG dependency readiness & retry counting

**Result:** Routing, approval flips, and simple validation run deterministically in Go and never wake up an LLM session.

## 2. Obsidian 1-Hop Context Packer (≤ 4 KB target)
- Naive CLI orchestrators force agents to re-read giant instruction files, full backlog markdown tables, and oversized skill docs every single run.
- Loom compiles a focused **Context Packet** from the SQLite `notes_index`: only the mission one-liner, compact role contract (~15 lines), 1-hop `[[wikilink]]` summaries, exact read/write paths, and explicit done criteria.
- If a run needs a deeper artifact, the agent reads **only that specific path**.

## 3. Persistent Session Resume Pool
- Loom stores `cli_session_id` per `(mission_id, role)` in SQLite.
- When a runner adapter supports session continuation, sequential runs for the same role **resume the warm session** instead of cold-starting.
- **Session Rotation / Compaction:** When a session exceeds a configured turn cap (default: `6` turns), Loom asks the closing step for a 5-line Obsidian summary, marks the session `rotated`, and starts fresh next time with zero stale bloat.

## 4. Batched Stages (Fewer Sequential Hops)
- Naive `spec` pipelines easily trigger 10–13+ sequential CLI invocations per feature.
- Loom coalesces closely coupled work into fewer, higher-signal runs:
  - `software-engineering`: `plan + spec + contract` batched cleanly; `backend` & `frontend` run in parallel via git worktrees; `auto_gate` (0 tokens) filters failures before calling `verifier`.
  - `ui-ux-design`: 2–3 directions generated in one structured studio pass + delta-only regeneration when the user tweaks Style Dials.

## 5. CLI Model Tiering
Each node in `pack.yaml` declares a tier:
- `fast`: summarization, indexing, minor revisions, triage
- `standard`: implementation, prototyping, research, drafting
- `deep`: architecture, variant exploration, synthesis, independent critique/verification

---

## Telemetry & Proof
Every run logs to SQLite `runs`:
- `packet_bytes` & `est_tokens_in` / `est_tokens_out`
- `resumed` (boolean)
- `model_tier`
- `duration_ms`
- `rule_transitions` vs `cli_transitions`

The **Efficiency Telemetry** view compares actual CLI calls & context bytes against a naive cold-start baseline so savings are measured, not guessed.
