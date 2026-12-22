package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// fakeConsentRepository is a minimal domain.ConsentRepository
// stand-in for the HTTP wiring tests in this package.
type fakeConsentRepository struct {
	granted map[domain.ConsentType]bool
}

func newFakeConsentRepository() *fakeConsentRepository {
	return &fakeConsentRepository{granted: map[domain.ConsentType]bool{}}
}

func (f *fakeConsentRepository) Grant(_ context.Context, userID uuid.UUID, t domain.ConsentType) (domain.Consent, error) {
	f.granted[t] = true
	return domain.Consent{UserID: userID, Type: t, Granted: true}, nil
}

func (f *fakeConsentRepository) Revoke(_ context.Context, userID uuid.UUID, t domain.ConsentType) (domain.Consent, error) {
	f.granted[t] = false
	return domain.Consent{UserID: userID, Type: t, Granted: false}, nil
}

func newConsentTestRouter(repo *fakeConsentRepository, verifier fakeVerifier) http.Handler {
	m := mediator.New()
	mediator.Register[appaccount.GrantConsentCommand, appaccount.ConsentResponse](m, appaccount.GrantConsentHandler{Repo: repo})
	mediator.Register[appaccount.RevokeConsentCommand, appaccount.ConsentResponse](m, appaccount.RevokeConsentHandler{Repo: repo})
	return httpapi.NewRouter(m, verifier)
}

func TestGrantConsent_GrantsAutoApply(t *testing.T) {
	userID := uuid.New()
	repo := newFakeConsentRepository()
	router := newConsentTestRouter(repo, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/me/consents/auto_apply/grant", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		Granted bool `json:"granted"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body.Granted {
		t.Fatal("expected granted=true")
	}
}

func TestRevokeConsent_RevokesAutoApply(t *testing.T) {
	userID := uuid.New()
	repo := newFakeConsentRepository()
	router := newConsentTestRouter(repo, fakeVerifier{userID: userID})

	grantReq := httptest.NewRequest(http.MethodPost, "/me/consents/auto_apply/grant", nil)
	grantReq.Header.Set("Authorization", "Bearer token")
	router.ServeHTTP(httptest.NewRecorder(), grantReq)

	req := httptest.NewRequest(http.MethodPost, "/me/consents/auto_apply/revoke", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		Granted bool `json:"granted"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Granted {
		t.Fatal("expected granted=false after revoke")
	}
}

func TestGrantConsent_NoAuth_Returns401(t *testing.T) {
	router := newConsentTestRouter(newFakeConsentRepository(), fakeVerifier{})

	req := httptest.NewRequest(http.MethodPost, "/me/consents/auto_apply/grant", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
