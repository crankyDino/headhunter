package account_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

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

func (f *fakeConsentRepository) HasConsent(_ context.Context, _ uuid.UUID, t domain.ConsentType) (bool, error) {
	return f.granted[t], nil
}

func TestGrantConsentHandler_Grants(t *testing.T) {
	repo := newFakeConsentRepository()
	h := account.GrantConsentHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), account.GrantConsentCommand{UserID: uuid.New(), Type: domain.ConsentTypeAutoApply})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Consent.Granted {
		t.Fatal("expected Granted=true")
	}
}

func TestRevokeConsentHandler_Revokes(t *testing.T) {
	repo := newFakeConsentRepository()
	userID := uuid.New()
	if _, err := repo.Grant(context.Background(), userID, domain.ConsentTypeAutoApply); err != nil {
		t.Fatalf("seed grant: %v", err)
	}
	h := account.RevokeConsentHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), account.RevokeConsentCommand{UserID: userID, Type: domain.ConsentTypeAutoApply})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Consent.Granted {
		t.Fatal("expected Granted=false after revoke")
	}
}
