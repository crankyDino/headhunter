// Package mediator decouples interfaces (HTTP handlers) from application use
// cases. A handler is registered once per request/response type pair; Send
// dispatches a request to its registered handler. See ADR-0002.
package mediator

import (
	"context"
	"errors"
	"fmt"
	"reflect"
)

// ErrNoHandler is wrapped by the error Send returns when no handler has been
// registered for the given request type.
var ErrNoHandler = errors.New("mediator: no handler registered for request type")

// Handler handles a single request type and produces a response.
type Handler[TReq any, TResp any] interface {
	Handle(ctx context.Context, req TReq) (TResp, error)
}

// Mediator holds the registered handlers, keyed by request type.
type Mediator struct {
	handlers map[reflect.Type]any
}

// New returns an empty Mediator ready for Register calls.
func New() *Mediator {
	return &Mediator{handlers: make(map[reflect.Type]any)}
}

// Register associates a handler with the request/response types TReq/TResp.
// Registering a second handler for the same TReq overwrites the first.
func Register[TReq any, TResp any](m *Mediator, h Handler[TReq, TResp]) {
	var zero TReq
	m.handlers[reflect.TypeOf(zero)] = h
}

// Send dispatches req to its registered handler. It returns an error
// wrapping ErrNoHandler if no handler was registered for TReq.
func Send[TReq any, TResp any](ctx context.Context, m *Mediator, req TReq) (TResp, error) {
	var zero TResp
	h, ok := m.handlers[reflect.TypeOf(req)]
	if !ok {
		return zero, fmt.Errorf("%w: %T", ErrNoHandler, req)
	}
	handler, ok := h.(Handler[TReq, TResp])
	if !ok {
		return zero, fmt.Errorf("mediator: handler registered for %T does not implement the expected response type", req)
	}
	return handler.Handle(ctx, req)
}
