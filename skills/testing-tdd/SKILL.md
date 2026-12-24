---
id: testing-tdd
title: TDD & Verification Testing (Router)
packs: [software-engineering]
roles: [backend, frontend, verifier]
stages: [build, verify]
budget_tokens: 200
when: always
source: ~/.gemini/config/skills/test-driven-development
---

# Testing & TDD — Public Skill Router

Route to the installed public testing skills:

| Scope | Installed Skill Path |
|---|---|
| Red-green-refactor TDD (`backend`, `frontend`, `verifier`) | `~/.gemini/config/skills/test-driven-development/SKILL.md` |
| E2E / browser verification (`frontend`, `verifier` when UI) | `~/.gemini/config/skills/playwright-testing/SKILL.md` |

**Loom rule:** Record exact test command + pass/fail output in the Obsidian `qa-report` note before claiming done.
