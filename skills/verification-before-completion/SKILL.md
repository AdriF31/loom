---
id: verification-before-completion
title: Verification Before Completion (Router)
packs: [software-engineering, ui-ux-design]
roles: [verifier, critic]
stages: [verify, critique]
router_tokens: 160
target_est_tokens: 900
when: always
source: ~/.gemini/config/skills/verification-before-completion
---

# Verification Before Completion — Public Skill Router

Enforces running fresh verification commands and reading their real output **before** claiming any task is passing or done.

- Target: `~/.gemini/config/skills/verification-before-completion/SKILL.md`
- **Loom rule:** Attach exact command output summary in the Obsidian `qa-report` / `critique` note.
