Follow `figcraft-review` to audit both `design.figcraft` (via `inspect_document` / `get_node` + `screenshot`) and the exported `prototype.html` for:
- **Structure & Auto Layout (40):** overflow (`children + gap + padding <= parent`), `clip: true`, semantic layer names, and **zero empty `0`-child state frames**.
- **Tokens & Visual Consistency (30):** consistent variables/styles, spacing, typography, no bare placeholder ellipses/boxes, and sync between `design.figcraft` and `prototype.html`.
- **Accessibility & Usability (30):** WCAG AA contrast (>= 4.5:1 body, >= 3:1 large text), tap targets >= 44px, and responsive reflow (`360 / 768 / 1280 px`).
Write critique with YAML frontmatter (`id`, `type: critique`, `mission`, `status`, `summary` <= 160 chars, `links`), a concise scorecard, and concrete PASS/FAIL findings citing exact layer names/IDs.
