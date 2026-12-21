package ingestion_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

// TestGreenhouseSource_Live_FetchesRealGitLabListings hits the real
// Greenhouse API — skipped unless HEADHUNTER_LIVE_NETWORK_TESTS=1, same
// opt-in pattern as the live-DB tests (requirePool), so `go test ./...`
// stays hermetic by default.
func TestGreenhouseSource_Live_FetchesRealGitLabListings(t *testing.T) {
	if os.Getenv("HEADHUNTER_LIVE_NETWORK_TESTS") == "" {
		t.Skip("HEADHUNTER_LIVE_NETWORK_TESTS not set; skipping live network test")
	}

	src := ingestion.NewGreenhouseSource(ingestion.DefaultGreenhouseBaseURL, &http.Client{Timeout: 10 * time.Second})

	listings, err := src.FetchListings(context.Background(), "gitlab")
	if err != nil {
		t.Fatalf("FetchListings against the real Greenhouse API: %v", err)
	}
	if len(listings) == 0 {
		t.Fatal("expected GitLab to have at least one open listing on Greenhouse")
	}
	for _, l := range listings {
		if l.Title == "" || l.Company == "" || l.URL == "" || l.ExternalID == "" {
			t.Fatalf("got an incompletely mapped listing: %+v", l)
		}
	}
}
