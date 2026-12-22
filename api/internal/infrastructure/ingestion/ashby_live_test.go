package ingestion_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

func TestAshbySource_Live_FetchesRealZapierListings(t *testing.T) {
	if os.Getenv("HEADHUNTER_LIVE_NETWORK_TESTS") == "" {
		t.Skip("HEADHUNTER_LIVE_NETWORK_TESTS not set; skipping live network test")
	}

	src := ingestion.NewAshbySource(ingestion.DefaultAshbyBaseURL, &http.Client{Timeout: 10 * time.Second})

	listings, err := src.FetchListings(context.Background(), "zapier")
	if err != nil {
		t.Fatalf("FetchListings against the real Ashby API: %v", err)
	}
	if len(listings) == 0 {
		t.Fatal("expected zapier to have at least one open listing on Ashby")
	}
	for _, l := range listings {
		if l.Title == "" || l.URL == "" || l.ExternalID == "" {
			t.Fatalf("got an incompletely mapped listing: %+v", l)
		}
	}
}
