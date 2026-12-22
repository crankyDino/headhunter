package account_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeUserSettingsRepository struct {
	settings domain.UserSettings
}

func (f *fakeUserSettingsRepository) GetOrCreate(_ context.Context, userID uuid.UUID) (domain.UserSettings, error) {
	f.settings.UserID = userID
	return f.settings, nil
}

func (f *fakeUserSettingsRepository) SetProcessingPaused(_ context.Context, userID uuid.UUID, paused bool) (domain.UserSettings, error) {
	f.settings = domain.UserSettings{UserID: userID, ProcessingPaused: paused}
	return f.settings, nil
}

func TestGetSettingsHandler_ReturnsTheCallersSettings(t *testing.T) {
	repo := &fakeUserSettingsRepository{settings: domain.UserSettings{ProcessingPaused: true}}
	h := account.GetSettingsHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), account.GetSettingsQuery{UserID: uuid.New()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Settings.ProcessingPaused {
		t.Fatal("expected the fake's ProcessingPaused=true to pass through")
	}
}

func TestUpdateSettingsHandler_SetsProcessingPaused(t *testing.T) {
	repo := &fakeUserSettingsRepository{}
	h := account.UpdateSettingsHandler{Repo: repo}
	userID := uuid.New()

	resp, err := h.Handle(context.Background(), account.UpdateSettingsCommand{UserID: userID, ProcessingPaused: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Settings.ProcessingPaused {
		t.Fatal("expected ProcessingPaused=true in the response")
	}
	if repo.settings.UserID != userID {
		t.Fatalf("got userID %v, want %v", repo.settings.UserID, userID)
	}
}
