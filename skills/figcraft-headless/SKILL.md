---
id: figcraft-headless
title: FigCraft Headless MCP Workflow
packs: [ui-ux-design, software-engineering]
roles: [designer, critic, frontend]
stages: [variants, design_variants, prototype, critique, polish, build]
router_tokens: 340
target_est_tokens: 340
when: ui_present
source: router -> FauziFerdiansyah/skill-figcraft (MIT)
---

# FigCraft Headless MCP (`figcraft-cli mcp --headless`)

Stage-routed wrapper around **`FauziFerdiansyah/skill-figcraft`** (installed in `.kiro/skills/`, `.claude/skills/`, `.agents/skills/`). **Load only 1–2 sub-skills per stage** to stay token-lean:

| Stage | Load sub-skill(s) |
|---|---|
| `variants` / `design_variants` | `figcraft-builder` + `figcraft-icons` (or `figcraft-svg` if custom art) |
| `prototype` | `figcraft-builder` + `figcraft-prototyper` (add `figcraft-typography` if font needed) |
| `critique` | `figcraft-review` |
| `polish` | `figcraft-builder` + `figcraft-review` (optional `figcraft-motion` for transitions) |
| `build` (frontend) | `figcraft` (read-only inspect) |

## Non-Negotiable Rules (Headless Mode)

1. **Verify root first:** Call `agent_folders` before reading or writing. It must point strictly to this project's `vault/30-design/`.
2. **Real structure & zero overflow:** Use `frame.presets` (or approved viewport), auto-layout with `clip: true`, and semantic layer names (`Screen/...`, `Card/...`, `Button/...`). Ensure `children + gap + padding <= parent` — never leave overflowing children or empty `0`-child state frames.
3. **No blank placeholders:** Source interface icons with `figcraft-icons` (Iconify API) or author editable vectors with `figcraft-svg` — never use bare pastel `ellipse`/rectangle placeholders.
4. **Verify visually before saving:** Call `inspect_document` / `get_node` and `screenshot` to inspect layout, clipping, and contrast before calling `save_file` as `vault/30-design/design.figcraft`.
5. **Re-open & keep before/after separate:** Headless sessions are stateless. On `prototype`, save baseline `design.figcraft` + `{{mission}}-prototype.html`. On `polish`, re-open `design.figcraft`, apply fixes, and save as **`design-polished.figcraft`** + **`{{mission}}-polished.html`** (never overwrite baseline so the user can compare before/after).
6. **Honest runtime limits:** In headless mode `proto.preview` does not open a window — never claim click-through playback was verified. Report manual click-through checks instead.
7. **Fallback:** If `figcraft` MCP is unavailable or errors, continue with self-contained HTML previews and note `FigCraft headless skipped: <reason>` in the design note.
8. **Persist variants early:** In `variants`, commit 2–3 compact directions with genuinely different layout geometry (not recolors of one wireframe; do not spend the whole run on 80+ `create_node` calls), then call `save_file` + `export` to write at least 2 `.png`/`.html` files into the mission's `vault/30-design/{{mission}}-variants/` directory and verify they exist on disk. In-memory documents and recolored clones fail `min_variants:2` / `distinct_variants:2`.
9. **Close every critique FAIL:** On `polish`, address every `❌ FAIL` item from `{{mission}}-critique.md` and document each fix in `{{mission}}-polish.md` using the same terms; cosmetic-only edits fail `critique_fixes`.
