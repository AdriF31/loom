---
id: prod-backend
title: Production Backend Engineering (Stack-Agnostic)
packs: [software-engineering]
roles: [architect, backend, verifier]
stages: [plan, contract, build, verify]
router_tokens: 340
target_est_tokens: 340
when: always
source: local
---

# Production Backend Rules

- **Layering:** Strict one-way flow: `handler/api → service/core → repository/store`. Keep transport, domain logic, and persistence cleanly separated.
- **Contract first:** Update API schema and versioned DB migrations before writing handler code. Never hand-edit generated files.
- **Errors:** Never ignore errors. Wrap with operation context; map domain errors to clean HTTP codes; never leak stack traces or internal SQL to clients.
- **Context & Timeouts:** Propagate cancellation/context and explicit timeouts into every DB, HTTP, and subprocess call. Handle graceful shutdown on `SIGINT`/`SIGTERM`.
- **Transactions & Idempotency:** Wrap multi-step state mutations in DB transactions. Make retried mutations/jobs idempotent.
- **Data access:** Parameterized queries only. Validate inputs at the boundary. Enforce pagination/limits on list endpoints.
- **Startup & Ops:** Validate required env/config at startup (fail fast). Emit structured logs (`level`, `msg`, `id`, `duration_ms`). Expose `/healthz` and `/readyz`.
- **Done check:** Run the repo's configured lint, unit/race test, and build commands (declared in `pack.yaml` or detected repo tooling) and paste real output.
