// Package ping is the first tracer-bullet use case: proves a request can
// flow from an HTTP handler, through the mediator, to an application
// handler, and back, with no domain/infrastructure dependencies yet.
package ping

import "context"

// Query is the mediator request for the ping use case. It carries no data.
type Query struct{}

// Response is the mediator response for the ping use case.
type Response struct {
	Message string
}

// Handler implements mediator.Handler[Query, Response].
type Handler struct{}

// Handle returns a static pong response.
func (Handler) Handle(_ context.Context, _ Query) (Response, error) {
	return Response{Message: "pong"}, nil
}
