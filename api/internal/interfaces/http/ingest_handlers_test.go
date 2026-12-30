package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appingest "github.com/crankyDino/headhunter/api/internal/application/ingestion"
	appsourceco "github.com/crankyDino/headhunter/api/internal/application/sourcecompany"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeCompanyListerAll struct {
	companies []domain.SourceCompany
}

func (f fakeCompanyListerAll) List(context.Context) ([]domain.SourceCompany, error) {
	return f.companies, nil
}

type fakeCompanyListerEnabled struct {
	companies []domain.SourceCompany
}

func (f fakeCompanyListerEnabled) ListEnabled(context.Context) ([]domain.SourceCompany, error) {
	return f.companies, nil
}

type fakeSourceFactory struct{}

func (fakeSourceFactory) NewSource(platform string) (domain.Source, error) {
	return nil, nil
}

var errUnauthorized = errors.New("invalid token")

func newIngestRouter(t *testing.T, verifier domain.TokenVerifier) http.Handler {
	t.Helper()
	m := mediator.New()
	mediator.Register[appingest.TriggerAllCommand, appingest.TriggerAllResponse](
		m, appingest.TriggerAllHandler{Companies: fakeCompanyListerEnabled{}, Sources: fakeSourceFactory{}},
	)
	mediator.Register[appsourceco.ListQuery, appsourceco.ListResponse](
		m, appsourceco.ListHandler{Companies: fakeCompanyListerAll{companies: []domain.SourceCompany{
			{ID: uuid.New(), Platform: "greenhouse", CompanySlug: "acme", Enabled: true},
		}}},
	)
	return httpapi.NewRouter(m, verifier)
}

func TestTriggerIngest_RequiresAuth(t *testing.T) {
	router := newIngestRouter(t, fakeVerifier{err: errUnauthorized})
	req := httptest.NewRequest(http.MethodPost, "/ingest", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestTriggerIngest_Authenticated_ReturnsResults(t *testing.T) {
	router := newIngestRouter(t, fakeVerifier{userID: uuid.New()})
	req := httptest.NewRequest(http.MethodPost, "/ingest", nil)
	req.Header.Set("Authorization", "Bearer irrelevant-with-a-fake-verifier")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		Results []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v; body=%s", err, rec.Body.String())
	}
}

func TestListSourceCompanies_RequiresAuth(t *testing.T) {
	router := newIngestRouter(t, fakeVerifier{err: errUnauthorized})
	req := httptest.NewRequest(http.MethodGet, "/source-companies", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestListSourceCompanies_Authenticated_ReturnsCompanies(t *testing.T) {
	router := newIngestRouter(t, fakeVerifier{userID: uuid.New()})
	req := httptest.NewRequest(http.MethodGet, "/source-companies", nil)
	req.Header.Set("Authorization", "Bearer irrelevant-with-a-fake-verifier")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d; body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var body struct {
		Companies []struct {
			Platform    string `json:"platform"`
			CompanySlug string `json:"company_slug"`
			Enabled     bool   `json:"enabled"`
		} `json:"companies"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v; body=%s", err, rec.Body.String())
	}
	if len(body.Companies) != 1 || body.Companies[0].Platform != "greenhouse" {
		t.Fatalf("got %+v, want one greenhouse company", body.Companies)
	}
}
