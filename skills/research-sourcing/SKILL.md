---
id: research-sourcing
title: Sourced Research & Atomic Obsidian Notes
packs: [research-writing, market-research, software-engineering, ui-ux-design]
roles: [editor, researcher, checker, analyst-lead, scout, architect, strategist]
stages: [scope, gather, fact_check, questions, signal_sweep, plan, brief]
budget_tokens: 350
when: always
---

# Research Sourcing & Atomic Note Rules

- **Primary sources first:** Prefer official docs, primary filings, benchmarks, papers, and direct product pages over aggregators or SEO blogs.
- **Cite every factual claim:** Attach source URL + access/publication date. Label unverified estimates explicitly as `ASSUMPTION` or `ESTIMATE`.
- **Atomic Obsidian notes:** Write one concept/source per note in `vault/20-research/` with valid YAML frontmatter:
  - `id`, `type`, `mission`, `status`, `summary` (≤ 160 chars), `links` (`[[wikilinks]]`), `tags`.
- **No raw dumps:** Distill key findings into concise bullets + quotes with context. Never paste giant scraped pages into downstream prompts.
- **Conflict handling:** When sources disagree, record both values, dates, and likely reasons rather than silently averaging.
