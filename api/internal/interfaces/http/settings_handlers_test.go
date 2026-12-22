package httpapi_test

import (
	"bytes"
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

type fakeSettingsRepository struct {
	settings map[uuid.UUID]domain.UserSettings
}

func newFakeSettingsRepository() *fakeSettingsRepository {
	return &fakeSettingsRepository{settings: map[uuid.UUID]domain.UserSettings{}}
}

func (f *fakeSettingsRepository) GetOrCreate(_ context.Context, userID uuid.UUID) (domain.UserSettings, error) {
	s, ok := f.settings[userID]
	if !ok {
		s = domain.UserSettings{UserID: userID}
		f.settings[userID] = s
	}
	return s, nil
}

func (f *fakeSettingsRepository) SetProcessingPaused(_ context.Context, userID uuid.UUID, paused bool) (domain.UserSettings, error) {
	s := domain.UserSettings{UserID: userID, ProcessingPaused: paused}
	f.settings[userID] = s
	return s, nil
}

func newSettingsTestRouter(repo *fakeSettingsRepository, verifier domain.TokenVerifier) http.Handler {
	m := mediator.New()
	mediator.Register[appaccount.GetSettingsQuery, appaccount.SettingsResponse](m, appaccount.GetSettingsHandler{Repo: repo})
	mediator.Register[appaccount.UpdateSettingsCommand, appaccount.SettingsResponse](m, appaccount.UpdateSettingsHandler{Repo: repo})
	return httpapi.NewRouter(m, verifier)
}

func TestGetMySettings_DefaultsToNotPaused(t *testing.T) {
	userID := uuid.New()
	router := newSettingsTestRouter(newFakeSettingsRepository(), fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodGet, "/me/settings", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		ProcessingPaused bool `json:"processing_paused"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ProcessingPaused {
		t.Fatal("got processing_paused=true by default, want false")
	}
}

func TestPatchMySettings_PausesProcessing(t *testing.T) {
	userID := uuid.New()
	repo := newFakeSettingsRepository()
	router := newSettingsTestRouter(repo, fakeVerifier{userID: userID})

	body, _ := json.Marshal(map[string]bool{"processing_paused": true})
	req := httptest.NewRequest(http.MethodPatch, "/me/settings", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if !repo.settings[userID].ProcessingPaused {
		t.Fatal("expected the repository to have ProcessingPaused=true after the PATCH")
	}
}

func TestMySettings_NoAuth_Returns401(t *testing.T) {
	router := newSettingsTestRouter(newFakeSettingsRepository(), fakeVerifier{})

	req := httptest.NewRequest(http.MethodGet, "/me/settings", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
