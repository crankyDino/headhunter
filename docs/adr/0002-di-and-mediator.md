# ADR-0002: Dependency injection and the mediator pattern

## Status
Accepted

## Context
Ashley asked for DI and a mediator pattern (the shape she's used to from the .NET/C# work stack, where MediatR + a DI container is standard). Go doesn't have an equivalent built-in, and this runs on a resource-constrained host (started at 2GB RAM), so a reflection-heavy DI container is a cost we should justify, not default to.

## Decision

**DI: explicit constructor injection, wired once.**
`cmd/server/main.go` is the single composition root: it constructs infrastructure clients, wraps them in repositories, constructs application handlers with those repositories, registers handlers on the mediator, and builds the HTTP router with the mediator injected into each handler. No `wire`/`fx`/reflection-based container. This is dependency injection in the literal sense (dependencies passed in via constructors) without the runtime/codegen overhead of a framework — idiomatic Go, and the cheapest option on this host.

**Mediator: a small generic dispatcher in `internal/platform/mediator`.**
```go
type Handler[TReq any, TResp any] interface {
    Handle(ctx context.Context, req TReq) (TResp, error)
}

func Register[TReq any, TResp any](m *Mediator, h Handler[TReq, TResp])
func Send[TReq any, TResp any](ctx context.Context, m *Mediator, req TReq) (TResp, error)
```
HTTP handlers call `mediator.Send(ctx, m, SomeQuery{...})` and never import `application` concrete types beyond the request/response shapes. Each use case (command or query) is one request type + one handler, independently unit-testable with faked `domain` interfaces, with no HTTP or DB concerns in the handler itself.

## Consequences
- `interfaces` is decoupled from `application`: swapping how a use case is implemented never touches the HTTP layer.
- Adding a use case is additive (new request + handler + one `Register` call), never an edit to the mediator itself.
- No runtime reflection surprises from a DI container; wiring mistakes are compile errors in `main.go`, not runtime panics.
- If the number of use cases grows large enough that manual registration in `main.go` becomes unwieldy, revisit — but that's a "when it hurts" decision, not a day-one one.
