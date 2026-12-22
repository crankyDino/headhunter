package ingestion_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

const ashbyFixture = `{
	"jobs": [
		{
			"id": "d4576c10-a27e-47fa-a056-30c898b9e672",
			"title": "Account Executive, Mid Market",
			"location": "NAMER",
			"publishedAt": "2026-08-26T18:09:24.238+00:00",
			"isListed": true,
			"isRemote": true,
			"workplaceType": "Remote",
			"jobUrl": "https://jobs.ashbyhq.com/zapier/d4576c10-a27e-47fa-a056-30c898b9e672",
			"descriptionPlain": "Sell Zapier's AI Orchestration platform."
		},
		{
			"id": "bbbb2222",
			"title": "Office Coordinator",
			"location": "San Francisco, CA",
			"publishedAt": "2026-07-01T00:00:00.000+00:00",
			"isListed": true,
			"isRemote": false,
			"workplaceType": "Onsite",
			"jobUrl": "https://jobs.ashbyhq.com/zapier/bbbb2222",
			"descriptionPlain": "Keep the SF office running."
		}
	]
}`

func TestAshbySource_FetchListings_MapsFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/posting-api/job-board/zapier" {
			t.Fatalf("got path %q, want /posting-api/job-board/zapier", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(ashbyFixture))
	}))
	defer server.Close()

	src := ingestion.NewAshbySource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "zapier")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if len(listings) != 2 {
		t.Fatalf("got %d listings, want 2", len(listings))
	}

	first := listings[0]
	if first.Source != "ashby" {
		t.Fatalf("got Source %q, want %q", first.Source, "ashby")
	}
	if first.ExternalID != "d4576c10-a27e-47fa-a056-30c898b9e672" {
		t.Fatalf("got ExternalID %q", first.ExternalID)
	}
	if first.Company != "zapier" {
		t.Fatalf("got Company %q, want the company slug", first.Company)
	}
	if first.RemoteType != domain.RemoteTypeRemote {
		t.Fatalf("got RemoteType %q, want remote (workplaceType is structured)", first.RemoteType)
	}
	if first.URL != "https://jobs.ashbyhq.com/zapier/d4576c10-a27e-47fa-a056-30c898b9e672" {
		t.Fatalf("got URL %q", first.URL)
	}
	if first.PostedAt.IsZero() {
		t.Fatal("expected PostedAt parsed from publishedAt")
	}

	second := listings[1]
	if second.RemoteType != domain.RemoteTypeOnsite {
		t.Fatalf("got RemoteType %q, want onsite", second.RemoteType)
	}
}

func TestAshbySource_FetchListings_UnknownSlug_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	src := ingestion.NewAshbySource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "a-company-that-does-not-exist")
	if err == nil {
		t.Fatal("expected an error for an unknown company slug")
	}
}
