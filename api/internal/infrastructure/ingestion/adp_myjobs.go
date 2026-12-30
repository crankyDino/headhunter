package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// DefaultADPMyJobsBaseURL is ADP's "myjobs" career-site product's real
// public host — NOT the same product as ADP Workforce Now (see
// adp_workforcenow.go), a different API on a different host entirely,
// despite both being "ADP".
const DefaultADPMyJobsBaseURL = "https://myjobs.adp.com"

// ADPMyJobsSource implements domain.Source against ADP's "myjobs"
// career-site product (myjobs.adp.com) — a public, unauthenticated
// JSON API, same no-ToS-ambiguity standing as Greenhouse/Lever/Ashby/
// Workable. The company slug is the career-site domain, e.g. "pbna"
// for PepsiCo Beverages North America.
type ADPMyJobsSource struct {
	baseURL string
	client  *http.Client
}

func NewADPMyJobsSource(baseURL string, client *http.Client) *ADPMyJobsSource {
	return &ADPMyJobsSource{baseURL: baseURL, client: client}
}

var _ domain.Source = (*ADPMyJobsSource)(nil)

type adpCareerSiteResponse struct {
	OrgOID     string `json:"orgoid"`
	ClientName string `json:"clientName"`
}

type adpMyJobsRequisitionsResponse struct {
	Count           int                    `json:"count"`
	JobRequisitions []adpMyJobsRequisition `json:"jobRequisitions"`
}

type adpMyJobsRequisition struct {
	ReqID                string                         `json:"reqId"`
	JobTitle             string                         `json:"jobTitle"`
	PostingDate          string                         `json:"postingDate"`
	JobDescription       string                         `json:"jobDescription"`
	RequisitionLocations []adpMyJobsRequisitionLocation `json:"requisitionLocations"`
}

type adpMyJobsRequisitionLocation struct {
	NameCode struct {
		LongName string `json:"longName"`
	} `json:"nameCode"`
}

// FetchListings does ADP myjobs' required two-call dance: resolve the
// tenant's orgoid from the career-site slug, then list requisitions
// with that orgoid as a header — the list call 400s without it, and
// it's not derivable from the slug itself.
func (s *ADPMyJobsSource) FetchListings(ctx context.Context, companySlug string) ([]domain.Listing, error) {
	orgOID, err := s.resolveOrgOID(ctx, companySlug)
	if err != nil {
		return nil, err
	}

	fetchURL := fmt.Sprintf(
		"%s/public/staffing/v1/job-requisitions?careerSiteDomain=%s&$top=100&$skip=0&$select=jobTitle,reqId,postingDate,jobDescription,requisitionLocations",
		s.baseURL, url.QueryEscape(companySlug),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ingestion: build adp-myjobs requisitions request: %w", err)
	}
	req.Header.Set("orgoid", orgOID)
	// The API silently returns an empty board for a wildcard
	// Accept-Language (Go's client sends none by default, which some
	// ADP tenants treat the same way) — an explicit header avoids a
	// false "no listings" result.
	req.Header.Set("Accept-Language", "en-US")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ingestion: fetch adp-myjobs listings for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ingestion: adp-myjobs returned status %d for company %q", resp.StatusCode, companySlug)
	}

	var parsed adpMyJobsRequisitionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("ingestion: decode adp-myjobs response for %q: %w", companySlug, err)
	}

	listings := make([]domain.Listing, 0, len(parsed.JobRequisitions))
	for _, req := range parsed.JobRequisitions {
		listings = append(listings, adpMyJobsRequisitionToListing(req, companySlug))
	}
	return listings, nil
}

func (s *ADPMyJobsSource) resolveOrgOID(ctx context.Context, companySlug string) (string, error) {
	siteURL := fmt.Sprintf("%s/public/staffing/v1/career-site/%s", s.baseURL, url.PathEscape(companySlug))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, siteURL, nil)
	if err != nil {
		return "", fmt.Errorf("ingestion: build adp-myjobs career-site request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ingestion: resolve adp-myjobs orgoid for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ingestion: adp-myjobs career-site lookup returned status %d for %q", resp.StatusCode, companySlug)
	}

	var site adpCareerSiteResponse
	if err := json.NewDecoder(resp.Body).Decode(&site); err != nil {
		return "", fmt.Errorf("ingestion: decode adp-myjobs career-site response for %q: %w", companySlug, err)
	}
	if strings.TrimSpace(site.OrgOID) == "" {
		return "", fmt.Errorf("ingestion: adp-myjobs career-site %q has no orgoid", companySlug)
	}
	return site.OrgOID, nil
}

func adpMyJobsRequisitionToListing(r adpMyJobsRequisition, companySlug string) domain.Listing {
	var location string
	if len(r.RequisitionLocations) > 0 {
		location = r.RequisitionLocations[0].NameCode.LongName
	}

	listing := domain.Listing{
		Source:     "adp-myjobs",
		ExternalID: r.ReqID,
		Title:      r.JobTitle,
		Company:    companySlug,
		Location:   location,
		// ADP myjobs has no structured remote/onsite field in the list
		// payload — unknown and shown, flagged, never silently dropped
		// (same policy as every other adapter's unclassifiable case).
		RemoteType:  domain.RemoteTypeUnknown,
		Description: r.JobDescription,
		// Always the real production host regardless of what base URL
		// this source was constructed with (tests point it at an
		// httptest server) — the posting URL is for a human to click,
		// not for this process to call.
		URL: fmt.Sprintf("%s/%s/cx/job-details?reqId=%s", DefaultADPMyJobsBaseURL, companySlug, r.ReqID),
	}
	if t, err := time.Parse(time.RFC3339, r.PostingDate); err == nil {
		listing.PostedAt = t
	}
	return listing
}
