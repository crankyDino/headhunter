package ingestion_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

func TestADPMyJobsSource_Live_FetchesRealPepsiCoListings(t *testing.T) {
	if os.Getenv("HEADHUNTER_LIVE_NETWORK_TESTS") == "" {
		t.Skip("HEADHUNTER_LIVE_NETWORK_TESTS not set; skipping live network test")
	}

	src := ingestion.NewADPMyJobsSource(ingestion.DefaultADPMyJobsBaseURL, &http.Client{Timeout: 10 * time.Second})

	listings, err := src.FetchListings(context.Background(), "pbna")
	if err != nil {
		t.Fatalf("FetchListings against the real ADP myjobs API: %v", err)
	}
	if len(listings) == 0 {
		t.Fatal("expected pbna (PepsiCo Beverages North America) to have at least one open listing")
	}
	for _, l := range listings {
		if l.Title == "" || l.URL == "" || l.ExternalID == "" {
			t.Fatalf("got an incompletely mapped listing: %+v", l)
		}
	}
}
