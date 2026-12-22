package ingestion_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

const leverFixture = `[
	{
		"id": "9987e81b-0d7c-4641-b63e-3e482bcbebf5",
		"text": ".Net Tech Lead",
		"categories": {
			"commitment": "Full-time",
			"department": "Security & IT",
			"location": "Romania",
			"team": "IT"
		},
		"country": "RO",
		"workplaceType": "remote",
		"createdAt": 1797872416854,
		"descriptionPlain": "This position is listed on behalf of a partner company.",
		"hostedUrl": "https://jobs.lever.co/jobgether/9987e81b-0d7c-4641-b63e-3e482bcbebf5",
		"applyUrl": "https://jobs.lever.co/jobgether/9987e81b-0d7c-4641-b63e-3e482bcbebf5/apply"
	},
	{
		"id": "aaaa1111-0000-0000-0000-000000000000",
		"text": "Office Manager",
		"categories": {
			"commitment": "Full-time",
			"location": "Berlin, Germany",
			"team": "Operations"
		},
		"country": "DE",
		"workplaceType": "onsite",
		"createdAt": 1797872000000,
		"descriptionPlain": "Keep the office running.",
		"hostedUrl": "https://jobs.lever.co/jobgether/aaaa1111",
		"applyUrl": "https://jobs.lever.co/jobgether/aaaa1111/apply"
	}
]`

func TestLeverSource_FetchListings_MapsFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v0/postings/jobgether" {
			t.Fatalf("got path %q, want /v0/postings/jobgether", r.URL.Path)
		}
		if r.URL.Query().Get("mode") != "json" {
			t.Fatalf("got mode=%q, want mode=json", r.URL.Query().Get("mode"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(leverFixture))
	}))
	defer server.Close()

	src := ingestion.NewLeverSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "jobgether")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if len(listings) != 2 {
		t.Fatalf("got %d listings, want 2", len(listings))
	}

	first := listings[0]
	if first.Source != "lever" {
		t.Fatalf("got Source %q, want %q", first.Source, "lever")
	}
	if first.ExternalID != "9987e81b-0d7c-4641-b63e-3e482bcbebf5" {
		t.Fatalf("got ExternalID %q", first.ExternalID)
	}
	if first.Title != ".Net Tech Lead" {
		t.Fatalf("got Title %q", first.Title)
	}
	if first.Company != "jobgether" {
		t.Fatalf("got Company %q, want the company slug", first.Company)
	}
	if first.Location != "Romania" {
		t.Fatalf("got Location %q", first.Location)
	}
	if first.RemoteType != domain.RemoteTypeRemote {
		t.Fatalf("got RemoteType %q, want remote (workplaceType=remote is structured, not a heuristic)", first.RemoteType)
	}
	if first.Description == "" {
		t.Fatal("expected Description to be populated from descriptionPlain")
	}
	if first.URL != "https://jobs.lever.co/jobgether/9987e81b-0d7c-4641-b63e-3e482bcbebf5" {
		t.Fatalf("got URL %q", first.URL)
	}
	if first.PostedAt.IsZero() {
		t.Fatal("expected PostedAt parsed from createdAt (epoch millis)")
	}

	second := listings[1]
	if second.RemoteType != domain.RemoteTypeOnsite {
		t.Fatalf("got RemoteType %q, want onsite", second.RemoteType)
	}
}

func TestLeverSource_FetchListings_NoOpenPostings_ReturnsEmptyNotError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	src := ingestion.NewLeverSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "a-company-with-no-open-roles")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(listings) != 0 {
		t.Fatalf("got %d listings, want 0", len(listings))
	}
}

func TestLeverSource_FetchListings_ToleratesUnescapedControlCharacters(t *testing.T) {
	// Lever's real API has been observed emitting literal unescaped
	// control characters (e.g. a raw newline) inside string values,
	// which is invalid per strict JSON and breaks naive decoding.
	fixtureWithRawNewline := "[{\"id\":\"x\",\"text\":\"Role\",\"categories\":{\"location\":\"Remote\"},\"workplaceType\":\"remote\",\"descriptionPlain\":\"Line one\nLine two (raw newline, not \\\\n)\",\"hostedUrl\":\"https://jobs.lever.co/acme/x\"}]"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(fixtureWithRawNewline))
	}))
	defer server.Close()

	src := ingestion.NewLeverSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "acme")
	if err != nil {
		t.Fatalf("expected the adapter to tolerate a raw control character, got: %v", err)
	}
	if len(listings) != 1 || listings[0].Title != "Role" {
		t.Fatalf("got %+v", listings)
	}
}
