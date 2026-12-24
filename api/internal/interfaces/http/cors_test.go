package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/application/ping"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func TestCORS_AddsHeadersAndHandlesPreflight(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := httpapi.CORS("*")(inner)

	req := httptest.NewRequest(http.MethodOptions, "/search-profiles", nil)
	req.Header.Set("Origin", "http://localhost:18099")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight: got status %d, want %d", rec.Code, http.StatusNoContent)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("preflight response missing Access-Control-Allow-Origin")
	}
	if rec.Header().Get("Access-Control-Allow-Headers") == "" {
		t.Fatal("preflight response missing Access-Control-Allow-Headers")
	}
}

func TestCORS_RealRequestGetsOriginHeaderAndReachesHandler(t *testing.T) {
	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	handler := httpapi.CORS("*")(inner)

	req := httptest.NewRequest(http.MethodGet, "/search-profiles", nil)
	req.Header.Set("Origin", "http://localhost:18099")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !called {
		t.Fatal("inner handler was never called for a real request")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("real response missing Access-Control-Allow-Origin")
	}
}

// TestCORS_WrapsTheRealRouter is a regression test for the composition-
// root wiring mistake that silently broke every browser request this
// session: CORS wasn't wired at all, which no synthetic-handler test
// above would catch, since it only proves the middleware works in
// isolation. This wraps the actual httpapi.NewRouter output — the same
// way cmd/server/main.go must — and hits a real, fully-registered
// route (/healthz, no auth needed) to prove the composition itself,
// not just the middleware, is correct.
func TestCORS_WrapsTheRealRouter(t *testing.T) {
	m := mediator.New()
	mediator.Register[ping.Query, ping.Response](m, ping.Handler{})
	handler := httpapi.CORS("*")(httpapi.NewRouter(m, fakeVerifier{}))

	req := httptest.NewRequest(http.MethodOptions, "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:18099")
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight through the real router: got status %d, want %d", rec.Code, http.StatusNoContent)
	}

	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:18099")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("real request through the real router: got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("real router response missing Access-Control-Allow-Origin")
	}
}
