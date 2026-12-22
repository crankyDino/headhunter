package account_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/account"
)

type fakeAccountDeleter struct {
	gotUserID uuid.UUID
	err       error
}

func (f *fakeAccountDeleter) DeleteAccount(_ context.Context, userID uuid.UUID) error {
	f.gotUserID = userID
	return f.err
}

func TestDeleteAccountHandler_PassesUserID(t *testing.T) {
	wantUserID := uuid.New()
	repo := &fakeAccountDeleter{}
	h := account.DeleteAccountHandler{Repo: repo}

	_, err := h.Handle(context.Background(), account.DeleteAccountCommand{UserID: wantUserID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.gotUserID != wantUserID {
		t.Fatalf("got userID %v, want %v", repo.gotUserID, wantUserID)
	}
}

func TestDeleteAccountHandler_PropagatesRepositoryError(t *testing.T) {
	repo := &fakeAccountDeleter{err: errors.New("boom")}
	h := account.DeleteAccountHandler{Repo: repo}

	_, err := h.Handle(context.Background(), account.DeleteAccountCommand{UserID: uuid.New()})
	if err == nil {
		t.Fatal("expected the repository's error to propagate")
	}
}
