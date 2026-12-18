package ping_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/application/ping"
)

func TestHandler_Handle_ReturnsPong(t *testing.T) {
	h := ping.Handler{}

	resp, err := h.Handle(context.Background(), ping.Query{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message != "pong" {
		t.Fatalf("got message %q, want %q", resp.Message, "pong")
	}
}
