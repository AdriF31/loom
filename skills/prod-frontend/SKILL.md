---
id: prod-frontend
title: Production Frontend Engineering (Router)
packs: [software-engineering, ui-ux-design]
roles: [frontend, designer, verifier]
stages: [prototype, build, verify]
router_tokens: 190
target_est_tokens: 1500
when: always
source: ~/.gemini/config/skills/react-best-practices
---

# Production Frontend — Public Skill Router

| Scope | Installed Skill Path |
|---|---|
| React/TS performance & rendering | `~/.gemini/config/skills/react-best-practices/SKILL.md` |
| Component composition & architecture | `~/.gemini/config/skills/composition-patterns/SKILL.md` |

**Loom rules (always apply):**
- Layering: `routes/views → features → shared`. Handle `loading`, `empty`, `error`, and `populated` states.
- Preview untrusted/agent-generated HTML strictly inside sandboxed `<iframe>` (`sandbox="allow-scripts"`, no `allow-same-origin`).
- UI/UX craft, motion, tokens, and responsive audit are owned by `impeccable`.
