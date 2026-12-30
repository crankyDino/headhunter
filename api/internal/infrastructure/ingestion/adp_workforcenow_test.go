package ingestion_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

const adpWFNRequisitionsFixture = `{
	"jobRequisitions": [
		{
			"itemID": "9200967524335_828",
			"requisitionTitle": "Data Engineer",
			"postDate": "2026-12-10T12:22:00",
			"requisitionLocations": [
				{"nameCode": {"shortName": " Johannesburg, SA, ZA"}}
			],
			"customFieldGroup": {
				"stringFields": [
					{"nameCode": {"codeValue": "ExternalJobID"}, "stringValue": "581613"},
					{"nameCode": {"codeValue": "JobClass"}, "stringValue": "Professional"}
				]
			}
		}
	]
}`

func TestADPWorkforceNowSource_FetchListings_MapsFields(t *testing.T) {
	var gotCid, gotCcID string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCid = r.URL.Query().Get("cid")
		gotCcID = r.URL.Query().Get("ccId")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(adpWFNRequisitionsFixture))
	}))
	defer server.Close()

	src := ingestion.NewADPWorkforceNowSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "d8eedab5-d750-47d2-ba1f-8bfec4820a1f:9200089593180_2")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if gotCid != "d8eedab5-d750-47d2-ba1f-8bfec4820a1f" {
		t.Fatalf("got cid %q", gotCid)
	}
	if gotCcID != "9200089593180_2" {
		t.Fatalf("got ccId %q", gotCcID)
	}
	if len(listings) != 1 {
		t.Fatalf("got %d listings, want 1", len(listings))
	}

	got := listings[0]
	if got.Source != "adp-workforcenow" {
		t.Fatalf("got Source %q, want adp-workforcenow", got.Source)
	}
	if got.ExternalID != "9200967524335_828" {
		t.Fatalf("got ExternalID %q, want the itemID", got.ExternalID)
	}
	if got.Title != "Data Engineer" {
		t.Fatalf("got Title %q", got.Title)
	}
	if got.Company != "d8eedab5-d750-47d2-ba1f-8bfec4820a1f:9200089593180_2" {
		t.Fatalf("got Company %q, want the full composite slug", got.Company)
	}
	if got.Location != "Johannesburg, SA, ZA" {
		t.Fatalf("got Location %q", got.Location)
	}
	if got.RemoteType != domain.RemoteTypeUnknown {
		t.Fatalf("got RemoteType %q, want unknown (no structured field in this API)", got.RemoteType)
	}
	if got.PostedAt.IsZero() {
		t.Fatal("expected PostedAt parsed from postDate (no timezone suffix)")
	}
	wantURL := "https://workforcenow.adp.com/mascsr/default/mdf/recruitment/recruitment.html?cid=d8eedab5-d750-47d2-ba1f-8bfec4820a1f&ccId=9200089593180_2&jobId=581613&lang=en_US"
	if got.URL != wantURL {
		t.Fatalf("got URL %q, want %q", got.URL, wantURL)
	}
}

func TestADPWorkforceNowSource_MalformedSlug_ReturnsErrorWithoutAnHTTPCall(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))
	defer server.Close()

	src := ingestion.NewADPWorkforceNowSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "not-a-composite-slug")
	if err == nil {
		t.Fatal("expected an error for a slug without the cid:ccId separator")
	}
	if called {
		t.Fatal("expected no HTTP call for an unparseable slug")
	}
}

func TestADPWorkforceNowSource_RequestFails_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	src := ingestion.NewADPWorkforceNowSource(server.URL, server.Client())

	_, err := src.FetchListings(context.Background(), "some-cid:some-ccid")
	if err == nil {
		t.Fatal("expected an error for a non-200 response")
	}
}

func TestADPWorkforceNowSource_FallsBackToItemIDWhenExternalJobIDMissing(t *testing.T) {
	fixture := `{"jobRequisitions": [{"itemID": "fallback-id", "requisitionTitle": "No External ID", "postDate": "2026-01-01T00:00:00", "requisitionLocations": [], "customFieldGroup": {"stringFields": []}}]}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(fixture))
	}))
	defer server.Close()

	src := ingestion.NewADPWorkforceNowSource(server.URL, server.Client())

	listings, err := src.FetchListings(context.Background(), "cid1:ccid1")
	if err != nil {
		t.Fatalf("FetchListings: %v", err)
	}
	if len(listings) != 1 {
		t.Fatalf("got %d listings, want 1", len(listings))
	}
	if listings[0].URL == "" {
		t.Fatal("expected a URL built from the itemID fallback")
	}
}
