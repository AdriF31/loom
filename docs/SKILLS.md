# Loom — Role-Scoped Skills Registry

**Version:** 0.5.0  
**Date:** 2026-12-24

Skills in Loom live under `skills/<skill-id>/SKILL.md` and are **explicitly scoped per role and pack**. Run `./scripts/sync-skills.sh` to symlink **26 public skills** from `~/.gemini/config/skills/` into `.kiro/skills/`, `.agents/skills/`, and `.claude/skills/` with zero duplication.

- **10 public-skill routers** (thin adapters pointing to `~/.gemini/config/skills/`): `impeccable`, `caveman`, `antislop-gate`, `testing-tdd`, `humanizer`, `systematic-debugging` (`when: bugfix`), `verification-before-completion`, `ponytail`, `prod-frontend`, `security-baseline`.
- **4 local compact / MCP router skills:** `prod-backend` (stack-agnostic), `research-sourcing` (Obsidian frontmatter contract), `market-synthesis` (adapted from `affaan-m/ECC` patterns), and **`figcraft-headless`** (stage-routed wrapper around the 8 MIT skills from **`FauziFerdiansyah/skill-figcraft`**).

---

## 1. Token Budget Fields
```yaml
router_tokens: 340           # size of Loom's router SKILL.md injected into Context Packet
target_est_tokens: 340       # expected tokens when agent opens the referenced public SKILL.md
```
Both values are tracked in SQLite `runs` telemetry so token estimates stay honest.

## 2. Installed FigCraft Public Skill Suite (`FauziFerdiansyah/skill-figcraft`, MIT)

Synced by `scripts/sync-skills.sh` into `.kiro/skills/`, `.agents/skills/`, and `.claude/skills/`. `skills/figcraft-headless/SKILL.md` routes **only 1–2 sub-skills per stage**:

| Stage | Sub-skill(s) loaded | Purpose |
|---|---|---|
| `variants` / `design_variants` | `figcraft-builder` + `figcraft-icons` *(or `figcraft-svg`)* | Native auto-layout, `clip: true`, semantic naming, Iconify icons / SVG vectors (no blank ellipses) |
| `prototype` | `figcraft-builder` + `figcraft-prototyper` *(+ `figcraft-typography`)* | Complete state frames (no `0`-child empty frames), wiring, `screenshot` check, save `design.figcraft` |
| `critique` | `figcraft-review` | 100-pt audit (Structure 40 / Tokens 30 / Accessibility 30) + overflow & missing-font checks |
| `polish` | `figcraft-builder` + `figcraft-review` *(optional `figcraft-motion`)* | Re-open `design.figcraft`, fix all `FAIL` items, save **`design-polished.figcraft`** + **`*-polished.html`** |
| `build` (frontend) | `figcraft` | Read-only inspect of approved frames & tokens |

> **Important:** `divikwu/figcraft` (and `figcraft-code-connect`) targets Figma Code Connect / plugins — **not** `figcraft-cli` / `.figcraft` files. Loom uses `FauziFerdiansyah/skill-figcraft`.

## 3. MVP Role × Skill Access Matrix

| Skill | Origin | Software Engineering | UI/UX Design | Research / Writing | Market Research |
|---|---|---|---|---|---|
| `impeccable` | Router → public *(max 2 refs/run)* | `designer`, `frontend`, `verifier` *(if UI)* | `strategist`, `designer`, `critic`, `frontend` | — | — |
| `figcraft-headless` | Router → `FauziFerdiansyah/skill-figcraft` | `designer`, `frontend` *(if UI)* | `designer`, `critic` | — | — |
| `caveman` | Router → public | `architect`, `backend`, `frontend`, `verifier` | `strategist`, `designer`, `critic` | `editor`, `researcher`, `writer`, `checker` | `analyst-lead`, `scout`, `strategist` |
| `ponytail` | Router → `DietrichGebert/ponytail` | `architect`, `backend`, `frontend`, `verifier` | — | — | — |
| `prod-frontend` | Router → `vercel-labs/agent-skills` | `frontend`, `verifier` | `designer` *(prototype)* | — | — |
| `security-baseline` | Router → `agamm/claude-code-owasp` | `architect`, `backend`, `frontend`, `verifier` | — | — | — |
| `testing-tdd` | Router → public | `backend`, `frontend`, `verifier` | — | — | — |
| `systematic-debugging` | Router → public *(on failure)* | `backend`, `frontend`, `verifier` | — | — | — |
| `verification-before-completion` | Router → public | `verifier` | `critic` | — | — |
| `antislop-gate` | Router → public *(substance/code)* | `backend`, `frontend`, `verifier` *(code)* | — | `checker` *(fact_check)* | `checker` *(fact_check)* |
| `humanizer` | Router → public *(final voice)* | — | — | `writer`, `editor` | `strategist` |
| `prod-backend` | Local compact *(stack-agnostic)* | `architect`, `backend`, `verifier` | — | — | — |
| `research-sourcing` | Local compact *(Obsidian schema)* | `architect` *(on demand)* | `strategist` *(on demand)* | `editor`, `researcher`, `checker` | `analyst-lead`, `scout` |
| `market-synthesis` | Local compact *(ECC patterns)* | — | — | — | `analyst-lead`, `scout`, `strategist` |

> **Compatibility guards:**
> - `caveman` + `ponytail`: `caveman` cuts prose tokens; `ponytail` cuts unnecessary code/abstractions. `caveman` reverts to full prose for security warnings, irreversible actions, and persisted code/docs/Obsidian notes. `ponytail` never trims error handling, validation, security checks, or required tests.
> - `antislop-gate` + `humanizer`: `antislop-gate` runs on `fact_check`/`verify` (substance & code comments); `humanizer` runs on `polish`/`report` (final prose voice). Zero stage overlap.
> - `impeccable`: Load **max 1–2 files** from `reference/` per run (files average 10–23 KB).
> - `figcraft-headless`: Always verify `agent_folders` points strictly to `<project>/vault/30-design/`, call `screenshot` before `save_file`, never overwrite baseline files during `polish`, and never claim headless `proto.preview` as runtime click-through verification.
