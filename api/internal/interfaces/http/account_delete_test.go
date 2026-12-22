package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appaccount "github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeAccountRepository struct {
	deleted map[uuid.UUID]bool
}

func (f *fakeAccountRepository) DeleteAccount(_ context.Context, userID uuid.UUID) error {
	if f.deleted == nil {
		f.deleted = make(map[uuid.UUID]bool)
	}
	f.deleted[userID] = true
	return nil
}

func TestDeleteMyAccount_DeletesTheCallersOwnAccount(t *testing.T) {
	userID := uuid.New()
	accountRepo := &fakeAccountRepository{}

	m := mediator.New()
	mediator.Register[appaccount.DeleteAccountCommand, appaccount.DeleteAccountResponse](m, appaccount.DeleteAccountHandler{Repo: accountRepo})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodDelete, "/me", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNoContent)
	}
	if !accountRepo.deleted[userID] {
		t.Fatal("expected the caller's own userID to be deleted")
	}
}

func TestDeleteMyAccount_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[appaccount.DeleteAccountCommand, appaccount.DeleteAccountResponse](m, appaccount.DeleteAccountHandler{Repo: &fakeAccountRepository{}})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodDelete, "/me", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

var _ domain.AccountRepository = (*fakeAccountRepository)(nil)
