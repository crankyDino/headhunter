package mediator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type greetRequest struct {
	Name string
}

type greetResponse struct {
	Message string
}

type greetHandler struct{}

func (greetHandler) Handle(_ context.Context, req greetRequest) (greetResponse, error) {
	return greetResponse{Message: "hello, " + req.Name}, nil
}

func TestSend_DispatchesToRegisteredHandler(t *testing.T) {
	m := mediator.New()
	mediator.Register[greetRequest, greetResponse](m, greetHandler{})

	resp, err := mediator.Send[greetRequest, greetResponse](context.Background(), m, greetRequest{Name: "Ashley"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message != "hello, Ashley" {
		t.Fatalf("got %q, want %q", resp.Message, "hello, Ashley")
	}
}

func TestSend_NoHandlerRegistered_ReturnsError(t *testing.T) {
	m := mediator.New()

	_, err := mediator.Send[greetRequest, greetResponse](context.Background(), m, greetRequest{Name: "Ashley"})
	if err == nil {
		t.Fatal("expected an error when no handler is registered, got nil")
	}
	if !errors.Is(err, mediator.ErrNoHandler) {
		t.Fatalf("got error %v, want it to wrap mediator.ErrNoHandler", err)
	}
}

type failingHandler struct{}

func (failingHandler) Handle(_ context.Context, _ greetRequest) (greetResponse, error) {
	return greetResponse{}, errors.New("boom")
}

func TestSend_HandlerError_IsPropagated(t *testing.T) {
	m := mediator.New()
	mediator.Register[greetRequest, greetResponse](m, failingHandler{})

	_, err := mediator.Send[greetRequest, greetResponse](context.Background(), m, greetRequest{Name: "Ashley"})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("got %v, want handler error 'boom' to be propagated", err)
	}
}
