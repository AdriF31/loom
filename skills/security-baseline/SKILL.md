---
id: security-baseline
title: OWASP Security Baseline (Router)
packs: [software-engineering]
roles: [architect, backend, frontend, verifier]
stages: [plan, contract, build, verify]
router_tokens: 190
target_est_tokens: 2000
when: always
source: ~/.gemini/config/skills/owasp-security
---

# OWASP Security — Public Skill Router

- Target: `~/.gemini/config/skills/owasp-security/SKILL.md` (OWASP Top 10, ASVS 5.0, Agentic AI security, multi-language checks).
- **Loom rules (always apply):**
  - Bind local daemon to `127.0.0.1` by default; require token auth for non-loopback + `X-Loom: 1` header on mutating routes.
  - Hard blocklist: never run `rm -rf`, `git push --force`, `git reset --hard`, or `sudo`.
