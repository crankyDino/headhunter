# ADR-0001: Clean architecture layering for the Go API

## Status
Accepted

## Context
The API owns business logic, scheduling, and DB access for a multi-user system with hard isolation and compliance requirements (see spec). We need layering that makes the two most dangerous mistakes — a user-scoping bug, and an LLM payload picking up raw PII — structurally hard to write, not just documented as a rule.

## Decision
Four layers, dependencies point inward only:

- **domain** — entities, value objects, repository/service interfaces. Zero external dependencies, zero imports from other layers.
- **application** — use cases, expressed as mediator commands/queries + handlers (see ADR-0002). Depends only on `domain` interfaces.
- **infrastructure** — implements `domain` interfaces: sqlc-generated DB access, Supabase/JWT clients, the LLM adapter, config. Depends on `domain`, never on `application` or `interfaces`.
- **interfaces** — HTTP handlers, router. Depends on `application` (via the mediator) and the composition root in `cmd/server/main.go`, never calls `infrastructure` directly.

Enforcement: `golangci-lint`'s `depguard` linter has explicit allow-lists per package, run in CI on every push. A boundary violation fails the build — it is not a style suggestion.

## Consequences
- Every repository interface lives in `domain`, so a test can fake it without touching a real database.
- Adding a new use case means adding a mediator request + handler in `application`, never modifying `interfaces` to reach into `infrastructure`.
- Slightly more files than a flat structure; worth it for a system whose core risk is "whose data is this."
