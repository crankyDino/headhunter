package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/application/ping"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func TestHealthz_ReturnsOKAndPong(t *testing.T) {
	m := mediator.New()
	mediator.Register[ping.Query, ping.Response](m, ping.Handler{})

	router := httpapi.NewRouter(m, fakeVerifier{})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "pong") {
		t.Fatalf("got body %q, want it to contain %q", rec.Body.String(), "pong")
	}
}

func TestHealthz_WrongMethod_ReturnsMethodNotAllowed(t *testing.T) {
	m := mediator.New()
	mediator.Register[ping.Query, ping.Response](m, ping.Handler{})

	router := httpapi.NewRouter(m, fakeVerifier{})
	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
