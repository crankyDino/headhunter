package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
)

type fakeVerifier struct {
	userID uuid.UUID
	err    error
}

func (f fakeVerifier) VerifyUserID(_ context.Context, _ string) (uuid.UUID, error) {
	return f.userID, f.err
}

func TestRequireAuth_MissingAuthorizationHeader_Returns401(t *testing.T) {
	handlerCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handlerCalled = true })

	mw := httpapi.RequireAuth(fakeVerifier{})(next)
	req := httptest.NewRequest(http.MethodGet, "/me/cvs", nil)
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if handlerCalled {
		t.Fatal("next handler must not run when auth is missing")
	}
}

func TestRequireAuth_MalformedAuthorizationHeader_Returns401(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler must not run for a malformed header")
	})

	mw := httpapi.RequireAuth(fakeVerifier{})(next)
	req := httptest.NewRequest(http.MethodGet, "/me/cvs", nil)
	req.Header.Set("Authorization", "NotBearer sometoken")
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRequireAuth_VerifierRejectsToken_Returns401(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler must not run when the verifier rejects the token")
	})

	mw := httpapi.RequireAuth(fakeVerifier{err: errors.New("expired")})(next)
	req := httptest.NewRequest(http.MethodGet, "/me/cvs", nil)
	req.Header.Set("Authorization", "Bearer expired.token.here")
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRequireAuth_ValidToken_PutsUserIDInContextAndCallsNext(t *testing.T) {
	wantID := uuid.New()
	var gotID uuid.UUID
	var gotOK bool
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID, gotOK = httpapi.UserIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	mw := httpapi.RequireAuth(fakeVerifier{userID: wantID})(next)
	req := httptest.NewRequest(http.MethodGet, "/me/cvs", nil)
	req.Header.Set("Authorization", "Bearer valid.token.here")
	rec := httptest.NewRecorder()

	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	if !gotOK {
		t.Fatal("expected a userID to be present in context")
	}
	if gotID != wantID {
		t.Fatalf("got userID %v, want %v", gotID, wantID)
	}
}
