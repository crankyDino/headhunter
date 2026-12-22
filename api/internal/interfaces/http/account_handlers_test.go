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

func newAccountTestRouter(cvRepo domain.CVRepository, spRepo domain.SearchProfileRepository, verifier domain.TokenVerifier) http.Handler {
	m := mediator.New()
	mediator.Register[appaccount.ExportDataQuery, appaccount.ExportDataResponse](m, appaccount.ExportDataHandler{CVs: cvRepo, SearchProfiles: spRepo})
	return httpapi.NewRouter(m, verifier)
}

func TestExportMyData_ReturnsOnlyTheCallersOwnData(t *testing.T) {
	userA, userB := uuid.New(), uuid.New()
	cvRepo := newFakeCVRepository()
	spRepo := newFakeSearchProfileRepository()

	if _, err := cvRepo.Create(context.Background(), userA, domain.CV{Label: "A's CV"}); err != nil {
		t.Fatalf("seed A's CV: %v", err)
	}
	if _, err := cvRepo.Create(context.Background(), userB, domain.CV{Label: "B's CV"}); err != nil {
		t.Fatalf("seed B's CV: %v", err)
	}
	if _, err := spRepo.Create(context.Background(), userA, domain.SearchProfile{Name: "A's profile"}); err != nil {
		t.Fatalf("seed A's profile: %v", err)
	}

	router := newAccountTestRouter(cvRepo, spRepo, fakeVerifier{userID: userA})
	req := httptest.NewRequest(http.MethodGet, "/me/export", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		CVs            []domain.CV            `json:"cvs"`
		SearchProfiles []domain.SearchProfile `json:"search_profiles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.CVs) != 1 || body.CVs[0].Label != "A's CV" {
		t.Fatalf("got CVs %+v, want exactly A's own CV", body.CVs)
	}
	if len(body.SearchProfiles) != 1 || body.SearchProfiles[0].Name != "A's profile" {
		t.Fatalf("got SearchProfiles %+v, want exactly A's own profile", body.SearchProfiles)
	}
}

func TestExportMyData_NoAuth_Returns401(t *testing.T) {
	router := newAccountTestRouter(newFakeCVRepository(), newFakeSearchProfileRepository(), fakeVerifier{})
	req := httptest.NewRequest(http.MethodGet, "/me/export", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
