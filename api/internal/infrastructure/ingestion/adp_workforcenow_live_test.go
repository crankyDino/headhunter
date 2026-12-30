package ingestion_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

// Klipboard's South Africa/Kenya career center — confirmed live
// 2026-12-30 with 14 open ZA-region listings.
const adpWFNLiveSlug = "d8eedab5-d750-47d2-ba1f-8bfec4820a1f:9200089593180_2"

func TestADPWorkforceNowSource_Live_FetchesRealKlipboardListings(t *testing.T) {
	if os.Getenv("HEADHUNTER_LIVE_NETWORK_TESTS") == "" {
		t.Skip("HEADHUNTER_LIVE_NETWORK_TESTS not set; skipping live network test")
	}

	src := ingestion.NewADPWorkforceNowSource(ingestion.DefaultADPWorkforceNowBaseURL, &http.Client{Timeout: 10 * time.Second})

	listings, err := src.FetchListings(context.Background(), adpWFNLiveSlug)
	if err != nil {
		t.Fatalf("FetchListings against the real ADP Workforce Now API: %v", err)
	}
	if len(listings) == 0 {
		t.Fatal("expected Klipboard's SA/Kenya career center to have at least one open listing")
	}
	for _, l := range listings {
		if l.Title == "" || l.URL == "" || l.ExternalID == "" {
			t.Fatalf("got an incompletely mapped listing: %+v", l)
		}
	}
}
