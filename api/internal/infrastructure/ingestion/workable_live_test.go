package ingestion_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

func TestWorkableSource_Live_FetchesRealStarlingListings(t *testing.T) {
	if os.Getenv("HEADHUNTER_LIVE_NETWORK_TESTS") == "" {
		t.Skip("HEADHUNTER_LIVE_NETWORK_TESTS not set; skipping live network test")
	}

	src := ingestion.NewWorkableSource(ingestion.DefaultWorkableBaseURL, &http.Client{Timeout: 10 * time.Second})

	listings, err := src.FetchListings(context.Background(), "starling-bank")
	if err != nil {
		t.Fatalf("FetchListings against the real Workable API: %v", err)
	}
	if len(listings) == 0 {
		t.Fatal("expected starling-bank to have at least one open listing on Workable")
	}
	for _, l := range listings {
		if l.Title == "" || l.URL == "" || l.ExternalID == "" {
			t.Fatalf("got an incompletely mapped listing: %+v", l)
		}
	}
}
