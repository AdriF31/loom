Audit `{{mission}}-prototype.html` directly against the brief's Design Tokens, Style Dials, Personal Taste Memory (`TASTE.md`), and Impeccable craft floor.
If rendered screenshots are listed under `## Rendered Screenshots`, inspect them visually for whitespace rhythm, eye hierarchy, alignment, clipping, and rendered contrast before judging.
Cover these 5 required sections with concrete `PASS` / `FAIL` findings citing exact CSS selectors/elements:
- `## Accessibility`: WCAG AA contrast (>= 4.5:1 body, >= 3:1 large), focus-visible states, tap targets >= 44px, no color-only status.
- `## Responsive`: reflow and overflow checks at `360 / 768 / 1280 px`, no clipped text or cramped columns.
- `## Motion`: 1 authored motion signature, purposeful transitions, `prefers-reduced-motion`, no infinite decorative loops.
- `## Copy`: realistic product copy, no placeholder text, no leaked spec wording, no emoji-as-UI-icons.
- `## Craft`: concrete brief tokens used (non-Inter font, color restraint), real inline `<svg>` icons (zero empty boxes), single elevation layer (no nested bordered cards), signature element present, tabular numerals.
Write YAML frontmatter (`id`, `type: critique`, `mission`, `status: draft`, `summary` <= 160 chars, `links`).
