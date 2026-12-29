package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appdigest "github.com/crankyDino/headhunter/api/internal/application/digest"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeUserLister struct {
	ids []uuid.UUID
	err error
}

func (f fakeUserLister) ListEligibleUserIDs(context.Context) ([]uuid.UUID, error) {
	return f.ids, f.err
}

func newDigestRouter(t *testing.T, secret string, lister fakeUserLister) http.Handler {
	t.Helper()
	m := mediator.New()
	mediator.Register[appdigest.ListEligibleUsersQuery, appdigest.ListEligibleUsersResponse](m, appdigest.ListEligibleUsersHandler{Digest: lister})
	return httpapi.NewRouter(m, fakeVerifier{}, httpapi.WithInternalTriggerSecret(secret))
}

func getDigestUsers(t *testing.T, router http.Handler, secret string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/internal/digest/users", nil)
	if secret != "" {
		req.Header.Set("X-Internal-Trigger-Secret", secret)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestDigestUsers_SecretUnset_EndpointDisabled(t *testing.T) {
	router := newDigestRouter(t, "", fakeUserLister{ids: []uuid.UUID{uuid.New()}})

	rec := getDigestUsers(t, router, "anything")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d — unset secret must fail closed", rec.Code, http.StatusNotFound)
	}
}

func TestDigestUsers_WrongSecret_Rejected(t *testing.T) {
	router := newDigestRouter(t, "real-secret", fakeUserLister{ids: []uuid.UUID{uuid.New()}})

	rec := getDigestUsers(t, router, "wrong-secret")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestDigestUsers_CorrectSecret_ReturnsZeroedSummaries(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	router := newDigestRouter(t, "real-secret", fakeUserLister{ids: []uuid.UUID{a, b}})

	rec := getDigestUsers(t, router, "real-secret")
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		Users []struct {
			UserID         string `json:"user_id"`
			Relevant       int    `json:"relevant"`
			AboveThreshold int    `json:"above_threshold"`
			ClosingSoon    int    `json:"closing_soon"`
		} `json:"users"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v; body=%s", err, rec.Body.String())
	}
	if len(body.Users) != 2 {
		t.Fatalf("got %d users, want 2", len(body.Users))
	}
	for _, u := range body.Users {
		if u.Relevant != 0 || u.AboveThreshold != 0 || u.ClosingSoon != 0 {
			t.Errorf("got non-zero counts for scaffold endpoint: %+v", u)
		}
	}
}
