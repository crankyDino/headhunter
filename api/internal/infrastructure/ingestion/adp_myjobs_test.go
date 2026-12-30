package ingestion_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"context"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

const adpCareerSiteFixture = `{"orgoid": "G4SED7FXSFECJWZ4", "clientName": "PepsiCo Beverages North America"}`

const adpMyJobsRequisitionsFixture = `{
	"count": 1,
	"jobRequisitions": [
		{
			"reqId": "5001215503310",
			"jobTitle": "Merchandiser",
			"postingDate": "2026-12-22T15:37:58Z",
			"jobDescription": "Stock shelves and build displays.",
			"requisitionLocations": [
				{"nameCode": {"longName": "Columbia, MD"}}
			]
		}
	]
}`

func TestADPMyJobsSource_FetchListings_ResolvesOrgOIDThenListsAndMapsFields(t *testing.T) {
	var sawOrgOIDHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/public/staffing/v1/career-site/pbna":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(adpCareerSiteFixture))
		case "/public/staffing/v1/job-requisitions":
			sawOrgOIDHeader = r.Header.Get("orgoid")
			if r.URL.Query().Get("careerSiteDomain") != "pbna" {
				t.Fatalf("got careerSiteDomain %q, want pbna", r.URL.Query().Get("careerSiteDomain"))
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(adpMyJobsRequisitionsFixture))
		default:
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
	}))
	defer server.Close()

	src := ingestion.NewADPMyJobsSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "pbna")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if sawOrgOIDHeader != "G4SED7FXSFECJWZ4" {
		t.Fatalf("got orgoid header %q, want the resolved orgoid", sawOrgOIDHeader)
	}
	if len(listings) != 1 {
		t.Fatalf("got %d listings, want 1", len(listings))
	}

	got := listings[0]
	if got.Source != "adp-myjobs" {
		t.Fatalf("got Source %q, want adp-myjobs", got.Source)
	}
	if got.ExternalID != "5001215503310" {
		t.Fatalf("got ExternalID %q", got.ExternalID)
	}
	if got.Title != "Merchandiser" {
		t.Fatalf("got Title %q", got.Title)
	}
	if got.Company != "pbna" {
		t.Fatalf("got Company %q, want the company slug", got.Company)
	}
	if got.Location != "Columbia, MD" {
		t.Fatalf("got Location %q", got.Location)
	}
	if got.RemoteType != domain.RemoteTypeUnknown {
		t.Fatalf("got RemoteType %q, want unknown (no structured field in this API)", got.RemoteType)
	}
	if got.PostedAt.IsZero() {
		t.Fatal("expected PostedAt parsed from postingDate")
	}
	if got.URL != "https://myjobs.adp.com/pbna/cx/job-details?reqId=5001215503310" {
		t.Fatalf("got URL %q", got.URL)
	}
}

func TestADPMyJobsSource_CareerSiteLookupFails_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	src := ingestion.NewADPMyJobsSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "a-company-that-does-not-exist")
	if err == nil {
		t.Fatal("expected an error when the career-site lookup 404s")
	}
}

func TestADPMyJobsSource_MissingOrgOID_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"orgoid": "", "clientName": "Empty"}`))
	}))
	defer server.Close()

	src := ingestion.NewADPMyJobsSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "empty-orgoid-co")
	if err == nil {
		t.Fatal("expected an error when the career-site response has no orgoid")
	}
}

func TestADPMyJobsSource_RequisitionsCallFails_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/public/staffing/v1/career-site/pbna":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(adpCareerSiteFixture))
		default:
			http.Error(w, "rate limited", http.StatusTooManyRequests)
		}
	}))
	defer server.Close()

	src := ingestion.NewADPMyJobsSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "pbna")
	if err == nil {
		t.Fatal("expected an error when the requisitions call fails")
	}
}
