---
id: caveman
title: Caveman Terse Communication (Router)
packs: [software-engineering, ui-ux-design, research-writing, market-research]
roles: [architect, backend, frontend, verifier, designer, strategist, critic, editor, researcher, writer, checker, analyst-lead, scout]
stages: [all]
budget_tokens: 200
when: always
source: ~/.gemini/config/skills/caveman
---

# Caveman — Public Skill Router

Route to the installed `caveman` skill family instead of duplicating rules:

| Task | Installed Skill Path |
|---|---|
| Default terse output | `~/.gemini/config/skills/caveman/SKILL.md` |
| Code/diff review | `~/.gemini/config/skills/caveman-review/SKILL.md` |
| Git commit messages | `~/.gemini/config/skills/caveman-commit/SKILL.md` |
| Cold-start repo search | `~/.gemini/config/skills/caveman-explore/SKILL.md` |

**Loom guardrail (with `ponytail`):** Break terse mode for security warnings, irreversible actions, and anything persisted outside chat (code, comments, commits, specs, Obsidian notes). Keep `ponytail`'s skipped/risk note to 1–2 terse lines; omit when empty.
