---
id: ponytail
title: Ponytail Minimalist Engineering (Router)
packs: [software-engineering]
roles: [architect, backend, frontend, verifier]
stages: [plan, contract, build, verify]
router_tokens: 180
target_est_tokens: 1200
when: always
source: ~/.gemini/config/skills/ponytail
---

# Ponytail — Public Skill Router

| Role / Stage | Installed Skill Path |
|---|---|
| Planning & building (`architect`, `backend`, `frontend`) | `~/.gemini/config/skills/ponytail/SKILL.md` |
| Diff/code review (`verifier`) | `~/.gemini/config/skills/ponytail-review/SKILL.md` |

**Loom guardrails:**
- Never skip error handling, validation, parameterized SQL, security checks, timeouts, or required tests (`prod-backend`, `security-baseline`, `testing-tdd`).
- With `caveman`: keep skipped/risk note to 1–2 terse lines; omit when empty.
