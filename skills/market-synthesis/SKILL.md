---
id: market-synthesis
title: Market Research Synthesis & Strategy
packs: [market-research]
roles: [analyst-lead, scout, strategist]
stages: [questions, signal_sweep, synthesis, report]
router_tokens: 380
target_est_tokens: 380
when: always
source: local (adapted from affaan-m/ECC market-research patterns)
---

# Market Synthesis Rules

- **Triangulate signals:** Cross-check each finding across ≥ 2 dimensions (competitor positioning, pricing/packaging, user sentiment/complaints).
- **Adversarial evidence evaluation:** Treat vendor landing pages, press releases, and marketing claims as *biased evidence to weigh*, never as objective truth.
- **Comparable matrix:** Normalize competitors on identical columns (segment, differentiator, pricing model, gap, evidence link). Mark unknowns as `TBD` — never invent numbers.
- **Market sizing (when scoped):** Separate TAM / SAM / SOM assumptions explicitly; show formula inputs and source dates. Flag stale metrics.
- **So-what discipline:** Separate *Observed Facts* → *Analytical Inference* → *Strategic Recommendation* → *Downside / Contrarian Risk*.
- **Confidence & output:** Tag major recommendations `High` / `Medium` / `Low` confidence. Deliver a crisp executive brief (≤ 1 page) backed by linked Obsidian atomic notes and comparison tables.
