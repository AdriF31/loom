---
id: antislop-gate
title: Anti-Slop Structure & Code Hygiene (Router)
packs: [research-writing, market-research, software-engineering]
roles: [checker, backend, frontend, verifier]
stages: [fact_check, verify]
router_tokens: 170
target_est_tokens: 1800
when: always
source: ~/.gemini/config/skills/antislop
---

# Anti-Slop — Public Skill Router

Focused strictly on **substance/structure checks** and **code comment hygiene** (no overlap with `humanizer`, which owns final prose voice, or `impeccable`, which owns UI/UX).

| Scope / Role | Installed Skill Path |
|---|---|
| Core substance filter (`checker`) | `~/.gemini/config/skills/antislop/SKILL.md` |
| Claim/copy bloat check (`checker` during `fact_check`) | `~/.gemini/config/skills/antislop-copywriting/SKILL.md` |
| Comment hygiene (`backend`, `frontend`, `verifier`) | `~/.gemini/config/skills/antislop-code/SKILL.md` |
