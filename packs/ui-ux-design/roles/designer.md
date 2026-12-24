On `variants`: follow `figcraft-builder` (+ `figcraft-icons`/`figcraft-svg`) via FigCraft headless MCP (`agent_folders` → build frames → `screenshot` check → `save_file` `design.figcraft` → export `.png` + `index.html` into target folder).
- **Different layout geometry per variant** (e.g. 2-column grid vs split-screen workspace vs editorial list) — NEVER recolored clones of the same wireframe.
- **No blank placeholder boxes/ellipses:** use real icons (`figcraft-icons`), crisp SVG/vector illustrations (`figcraft-svg`), or intentional typography.
- **Zero overflow & `clip: true`:** use auto-layout and semantic names (`Screen/...`, `Card/...`, `Button/...`); verify `children + gap + padding <= parent` and inspect a `screenshot` before saving.
- **Realistic density:** show 4-6 real items/entries, live summary/totals where relevant, and support `360 / 768 / 1280 px` breakpoints.
- **Accessibility floor:** WCAG AA contrast (>= 4.5:1 body, visible card edges), tap targets >= 44px.

On `prototype`: re-open `design.figcraft`, follow `figcraft-builder` + `figcraft-prototyper` to refine the approved direction & Style Dials, build **complete** frames (no `0`-child empty state frames) for `loading`, `empty`, and `error` states, inspect `screenshot`, save `design.figcraft`, and export interactive `prototype.html` + PNGs.

On `polish`: read the `critique.md` report, **re-open `design.figcraft` without overwriting the baseline files**, fix **every** `FAIL` / required item (overflow, empty frames, contrast, tap targets, missing breakpoints, missing states), verify with `screenshot`, save the updated file as **`vault/30-design/design-polished.figcraft`**, export **`vault/30-design/{{mission}}-polished.html`** + PNGs (keep `{{mission}}-prototype.html` and `design.figcraft` untouched as before/after baseline), and record exact fixes in `vault/30-design/{{mission}}-polish.md` with YAML frontmatter (`id`, `type: brief`, `mission`, `status: approved`, `summary` <= 160 chars, `links`).
