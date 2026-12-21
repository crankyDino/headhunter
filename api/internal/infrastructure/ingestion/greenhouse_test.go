package ingestion_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

const greenhouseFixture = `{
	"jobs": [
		{
			"id": 8962191002,
			"title": "Backend Engineer (Go), Primitives: Workflow Engine",
			"company_name": "GitLab",
			"absolute_url": "https://job-boards.greenhouse.io/gitlab/jobs/8962191002",
			"location": {"name": "Remote, United Kingdom"},
			"first_published": "2026-12-01T04:32:27-05:00",
			"application_deadline": null
		},
		{
			"id": 8955474002,
			"title": "Associate Backend Engineer",
			"company_name": "GitLab",
			"absolute_url": "https://job-boards.greenhouse.io/gitlab/jobs/8955474002",
			"location": {"name": "Berlin, Germany"},
			"first_published": "2026-12-08T19:03:42-05:00",
			"application_deadline": "2027-01-15"
		}
	]
}`

func TestGreenhouseSource_FetchListings_MapsFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/boards/gitlab/jobs" {
			t.Fatalf("got path %q, want /v1/boards/gitlab/jobs", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(greenhouseFixture))
	}))
	defer server.Close()

	src := ingestion.NewGreenhouseSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "gitlab")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if len(listings) != 2 {
		t.Fatalf("got %d listings, want 2", len(listings))
	}

	first := listings[0]
	if first.Source != "greenhouse" {
		t.Fatalf("got Source %q, want %q", first.Source, "greenhouse")
	}
	if first.ExternalID != "8962191002" {
		t.Fatalf("got ExternalID %q, want %q", first.ExternalID, "8962191002")
	}
	if first.Title != "Backend Engineer (Go), Primitives: Workflow Engine" {
		t.Fatalf("got Title %q", first.Title)
	}
	if first.Company != "GitLab" {
		t.Fatalf("got Company %q, want %q", first.Company, "GitLab")
	}
	if first.Location != "Remote, United Kingdom" {
		t.Fatalf("got Location %q", first.Location)
	}
	if first.RemoteType != domain.RemoteTypeRemote {
		t.Fatalf("got RemoteType %q, want %q (location contains 'Remote')", first.RemoteType, domain.RemoteTypeRemote)
	}
	if first.URL != "https://job-boards.greenhouse.io/gitlab/jobs/8962191002" {
		t.Fatalf("got URL %q", first.URL)
	}
	if first.PostedAt.IsZero() {
		t.Fatal("expected PostedAt to be parsed from first_published")
	}
	if first.ClosingDate != nil {
		t.Fatalf("expected a nil ClosingDate for a null application_deadline, got %v", first.ClosingDate)
	}

	second := listings[1]
	if second.RemoteType != domain.RemoteTypeUnknown {
		t.Fatalf("got RemoteType %q, want %q (location has no remote signal)", second.RemoteType, domain.RemoteTypeUnknown)
	}
	if second.ClosingDate == nil {
		t.Fatal("expected a parsed ClosingDate for application_deadline '2027-01-15'")
	}
}

func TestGreenhouseSource_FetchListings_UnknownSlug_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	src := ingestion.NewGreenhouseSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "a-company-that-does-not-exist")
	if err == nil {
		t.Fatal("expected an error for an unknown company slug (404)")
	}
}

func TestGreenhouseSource_FetchListings_MalformedJSON_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer server.Close()

	src := ingestion.NewGreenhouseSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "gitlab")
	if err == nil {
		t.Fatal("expected an error for a malformed response body")
	}
}
