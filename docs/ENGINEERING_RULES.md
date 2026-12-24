# Loom — Production-Ready Software Engineering Rules

**Version:** 0.1.0  
**Date:** 2026-12-24

These rules govern every `software-engineering` mission run by Loom. They are intentionally **actionable and token-lean** so agents follow them without blowing context budgets.

> **Enforcement Principle:** Anything checkable by a command runs as a **0-token automated gate** before the independent `verifier` agent is ever invoked.

---

## 1. Architecture & Boundaries
1. **One-way dependencies:** Backend `handler/api → service/core → repository/store`. Frontend `routes/views → features → shared`. Never create circular imports.
2. **Contract first:** API schemas (OpenAPI/TS types) and DB migrations are updated **before** handler/UI code. Never hand-edit generated files.
3. **Single responsibility:** Keep files and functions cohesive and focused; split by domain responsibility rather than dumping everything into one utility file.
4. **No speculative abstractions:** Build only what the current spec requires (YAGNI). Reuse existing helpers before creating new ones.

## 2. Reliability & Correctness
5. **Explicit error handling:** Never swallow errors or use empty `catch`/`_` discards on meaningful operations. Wrap errors with context (operation + entity ID) without leaking secrets or stack traces to clients.
6. **Timeouts & cancellation:** Propagate `context.Context` / `AbortSignal` through every I/O, HTTP, DB, and subprocess call. No unbounded retries or infinite loops.
7. **Startup validation:** Validate required config/env vars at startup and fail fast with clear error messages.
8. **Idempotency & transactions:** Wrap multi-step state mutations in DB transactions. Make retried mutations/jobs idempotent where applicable.
9. **Graceful shutdown:** Handle `SIGINT`/`SIGTERM` cleanly — stop accepting new work, drain in-flight operations with a timeout, close DB/handles.

## 3. Security & Privacy
10. **Parameterized queries only:** Never concatenate untrusted input into SQL, shell commands, or file paths.
11. **Strict input validation:** Validate body, query, path params, and upload types/sizes at the boundary with explicit allowlists.
12. **Secret hygiene:** Read secrets only from environment variables or OS secret stores. Never hardcode, log, or commit tokens/keys/credentials.
13. **Auth & authorization:** Enforce authentication and object-level authorization inside the server/service layer — never rely on client-side checks.
14. **Safe rendering:** Escape user/agent text by default. Any generated HTML preview (e.g., Variant Explorer) runs inside a sandboxed `<iframe>` without parent/API access.
15. **Hard blocklist:** Never run `rm -rf`, `git push --force`, `git reset --hard`, `sudo`, or drop production data without explicit human approval.

## 4. Testing & Verification
16. **Tests ship with code:** Every new feature includes unit tests for core logic and at least one integration/contract test for boundaries.
17. **Bug fix = failing test first:** Reproduce the bug in a failing test before patching, then prove the test passes.
18. **Deterministic tests:** No flaky sleeps, hidden network calls, or reliance on global test execution order. Use fake runners/temp dirs/in-memory or isolated test DBs.
19. **Evidence before "done":** Never claim completion without pasting passing command output from the relevant lint, test, race, and build gates.

## 5. Observability & UI Production Readiness
20. **Structured logging:** Use structured logs (`level`, `msg`, `mission_id`/`request_id`, `duration_ms`). Never log PII or secrets.
21. **Health checks:** Expose `/healthz` (liveness) and `/readyz` (readiness verifying DB/dependencies).
22. **Complete UI states:** Every interactive view handles `loading`, `empty`, `error` (with recovery action), and `populated` states — plus keyboard navigation, visible focus rings, and WCAG AA contrast.
23. **Comment hygiene:** Write self-explanatory code. Keep comments concise and focused on *why*, not restating *what* the code does.

---

## Enforcement Matrix

| Check | Automated (0-Token Gate) | Independent `verifier` Agent |
|---|---|---|
| Build compiles cleanly | `go build` / `npm run build` | Confirms no skipped targets |
| Static analysis & formatting | `go vet` / `tsc --noEmit` / `eslint` | Reviews architectural layering |
| Unit & race tests | `go test -race ./...` / `vitest run` | Checks test quality & edge cases |
| Hardcoded secrets / banned cmds | Regex/policy scan (`gitleaks` or built-in) | Reviews authz/input validation logic |
| UI contrast / overflow / states | Automated checks / Playwright (when UI) | Inspects rendered states & copy |
| Obsidian frontmatter & links | `frontmatter_valid`, `wikilinks_valid` | Verifies spec traceability |
