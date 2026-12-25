Output **HTML-first** self-contained files (inline `<style>` + `<script>` + inline `<svg>` icons).

On `variants`: read ONLY the brief, then immediately write 3 genuinely distinct HTML files **one at a time** (do NOT batch all 3 into one giant tool turn; keep each file crisp ~120–220 lines) inside the target folder (`variant-a-*.html`, `variant-b-*.html`, `variant-c-*.html`). Do NOT explore unrelated repo docs/strategy files. Remove any stale variant files first if retrying.
- **3 truly divergent visual worlds** — NEVER share the exact same font + palette across all 3 variants:
  - Vary **layout geometry** (e.g., split studio vs editorial rail vs asymmetric dock)
  - Vary **typography pairing** (3 distinct non-Inter Google Font pairings)
  - Vary **color temperature & density** (e.g., warm light editorial vs crisp high-contrast studio vs focused dark/tinted mode; honor brief tokens as World A anchor)
- **Craft constraints:** color restraint (1–2 accents max, muted >= 4.5:1), clear type scale ratio, generous inter-group spacing, and 1 authored motion signature.
- **No placeholders or emoji icons:** embed crisp inline `<svg viewBox="0 0 24 24">` icons (16–20px, `stroke="currentColor"`). Never leave empty `icon-*`/`avatar-*` divs, bare colored squares/circles, or emoji glyphs (`👋`, `📊`, `💬`, `⏰`).
- **One elevation layer:** hairline border OR subtle shadow — never nested bordered `.panel > .card`.
- **Responsive & accessible:** fluid `360 / 768 / 1280 px` layout with zero horizontal overflow, WCAG AA contrast (>= 4.5:1), tap targets >= 44px, and 4–6 realistic items.

On `prototype`: refine the approved variant into `vault/30-design/{{mission}}-prototype.html` with working JS interactions (tabs, filters, modal/drawer, state switcher for `default`/`loading`/`empty`/`error`).

On `polish`: keep `{{mission}}-prototype.html` untouched as baseline. Fix every `FAIL` in `critique.md`, write `vault/30-design/{{mission}}-polished.html`, and record exact fixes in `vault/30-design/{{mission}}-polish.md` with YAML frontmatter (`id`, `type: brief`, `mission`, `status: approved`, `summary` <= 160 chars, `links`).
