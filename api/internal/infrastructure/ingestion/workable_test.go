package ingestion_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

const workableFixture = `{
	"name": "Starling",
	"jobs": [
		{
			"title": "Android Engineer - Engine by Starling",
			"shortcode": "4A1A00B7C8",
			"telecommuting": false,
			"url": "https://apply.workable.com/j/4A1A00B7C8",
			"published_on": "2026-09-22",
			"country": "United Kingdom",
			"city": "London",
			"description": "<p>Join our Android team.</p>"
		},
		{
			"title": "Remote Support Engineer",
			"shortcode": "9Z9Z9Z9Z9Z",
			"telecommuting": true,
			"url": "https://apply.workable.com/j/9Z9Z9Z9Z9Z",
			"published_on": "2026-08-01",
			"country": "United Kingdom",
			"city": "",
			"description": "<p>Fully remote role.</p>"
		}
	]
}`

func TestWorkableSource_FetchListings_MapsFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/widget/accounts/starling-bank" {
			t.Fatalf("got path %q, want /api/v1/widget/accounts/starling-bank", r.URL.Path)
		}
		if r.URL.Query().Get("details") != "true" {
			t.Fatalf("got details=%q, want details=true", r.URL.Query().Get("details"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(workableFixture))
	}))
	defer server.Close()

	src := ingestion.NewWorkableSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "starling-bank")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if len(listings) != 2 {
		t.Fatalf("got %d listings, want 2", len(listings))
	}

	first := listings[0]
	if first.Source != "workable" {
		t.Fatalf("got Source %q, want %q", first.Source, "workable")
	}
	if first.ExternalID != "4A1A00B7C8" {
		t.Fatalf("got ExternalID %q", first.ExternalID)
	}
	if first.Company != "starling-bank" {
		t.Fatalf("got Company %q, want the company slug", first.Company)
	}
	if first.Location != "London, United Kingdom" {
		t.Fatalf("got Location %q", first.Location)
	}
	if first.RemoteType != domain.RemoteTypeOnsite {
		t.Fatalf("got RemoteType %q, want onsite (telecommuting=false)", first.RemoteType)
	}
	if first.URL != "https://apply.workable.com/j/4A1A00B7C8" {
		t.Fatalf("got URL %q", first.URL)
	}
	if first.PostedAt.IsZero() {
		t.Fatal("expected PostedAt parsed from published_on")
	}
	if first.Description == "" {
		t.Fatal("expected Description to be populated")
	}

	second := listings[1]
	if second.RemoteType != domain.RemoteTypeRemote {
		t.Fatalf("got RemoteType %q, want remote (telecommuting=true)", second.RemoteType)
	}
	if second.Location != "United Kingdom" {
		t.Fatalf("got Location %q, want just the country when city is empty", second.Location)
	}
}

func TestWorkableSource_FetchListings_UnknownSlug_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	src := ingestion.NewWorkableSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "a-company-that-does-not-exist")
	if err == nil {
		t.Fatal("expected an error for an unknown company slug")
	}
}
