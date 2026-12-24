---
id: systematic-debugging
title: Systematic Debugging (Router)
packs: [software-engineering]
roles: [backend, frontend, verifier]
stages: [build, verify]
router_tokens: 160
target_est_tokens: 1500
when: bugfix
source: ~/.gemini/config/skills/systematic-debugging
---

# Systematic Debugging — Public Skill Router

Use whenever a test, build, or runtime behavior fails unexpectedly — **before** guessing fixes. Cuts trial-and-error token burn.

- Target: `~/.gemini/config/skills/systematic-debugging/SKILL.md`
- **Loom rule:** Stop after 2 failed fix attempts with no root-cause evidence and escalate or log findings in the Obsidian mission note.
