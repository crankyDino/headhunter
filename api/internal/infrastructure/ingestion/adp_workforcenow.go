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

// DefaultADPWorkforceNowBaseURL is ADP Workforce Now's real public
// host — a different product and a different API from ADP myjobs (see
// adp_myjobs.go), despite the shared "ADP" branding.
const DefaultADPWorkforceNowBaseURL = "https://workforcenow.adp.com"

// adpWorkforceNowSlugSeparator joins the two IDs this product requires
// into domain.SourceCompany's single CompanySlug string field: a cid
// (tenant UUID) and a ccId (career-center ID within that tenant). A
// colon is safe because cid is a UUID (hyphens only) and ccId uses
// underscores, so a first-colon split is unambiguous.
const adpWorkforceNowSlugSeparator = ":"

// ADPWorkforceNowSource implements domain.Source against ADP Workforce
// Now's public, unauthenticated career-center staffing API
// (workforcenow.adp.com) — same no-ToS-ambiguity standing as the other
// adapters. Unlike every other adapter here, one tenant (cid) can have
// several career centers (ccId) — e.g. a company's "global" board and
// a regional one are different ccIds under the same cid — so the slug
// is a composite "cid:ccId", not a single ID.
type ADPWorkforceNowSource struct {
	baseURL string
	client  *http.Client
}

func NewADPWorkforceNowSource(baseURL string, client *http.Client) *ADPWorkforceNowSource {
	return &ADPWorkforceNowSource{baseURL: baseURL, client: client}
}

var _ domain.Source = (*ADPWorkforceNowSource)(nil)

type adpWFNRequisitionsResponse struct {
	JobRequisitions []adpWFNRequisition `json:"jobRequisitions"`
}

type adpWFNRequisition struct {
	ItemID               string                 `json:"itemID"`
	RequisitionTitle     string                 `json:"requisitionTitle"`
	PostDate             string                 `json:"postDate"`
	RequisitionLocations []adpWFNLocation       `json:"requisitionLocations"`
	CustomFieldGroup     adpWFNCustomFieldGroup `json:"customFieldGroup"`
}

type adpWFNLocation struct {
	NameCode struct {
		ShortName string `json:"shortName"`
	} `json:"nameCode"`
}

type adpWFNCustomFieldGroup struct {
	StringFields []adpWFNStringField `json:"stringFields"`
}

type adpWFNStringField struct {
	NameCode struct {
		CodeValue string `json:"codeValue"`
	} `json:"nameCode"`
	StringValue string `json:"stringValue"`
}

func parseADPWorkforceNowSlug(companySlug string) (cid, ccID string, err error) {
	parts := strings.SplitN(companySlug, adpWorkforceNowSlugSeparator, 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("ingestion: adp-workforcenow company slug %q must be \"cid:ccId\"", companySlug)
	}
	return parts[0], parts[1], nil
}

func (s *ADPWorkforceNowSource) FetchListings(ctx context.Context, companySlug string) ([]domain.Listing, error) {
	cid, ccID, err := parseADPWorkforceNowSlug(companySlug)
	if err != nil {
		return nil, err
	}

	fetchURL := fmt.Sprintf(
		"%s/mascsr/default/careercenter/public/events/staffing/v1/job-requisitions?cid=%s&ccId=%s&lang=en_US",
		s.baseURL, url.QueryEscape(cid), url.QueryEscape(ccID),
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ingestion: build adp-workforcenow request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ingestion: fetch adp-workforcenow listings for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ingestion: adp-workforcenow returned status %d for company %q", resp.StatusCode, companySlug)
	}

	var parsed adpWFNRequisitionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("ingestion: decode adp-workforcenow response for %q: %w", companySlug, err)
	}

	listings := make([]domain.Listing, 0, len(parsed.JobRequisitions))
	for _, r := range parsed.JobRequisitions {
		listings = append(listings, adpWFNRequisitionToListing(r, companySlug, cid, ccID))
	}
	return listings, nil
}

func adpWFNRequisitionToListing(r adpWFNRequisition, companySlug, cid, ccID string) domain.Listing {
	var location string
	if len(r.RequisitionLocations) > 0 {
		location = strings.TrimSpace(r.RequisitionLocations[0].NameCode.ShortName)
	}

	externalJobID := r.ItemID
	for _, f := range r.CustomFieldGroup.StringFields {
		if f.NameCode.CodeValue == "ExternalJobID" && f.StringValue != "" {
			externalJobID = f.StringValue
			break
		}
	}

	listing := domain.Listing{
		Source:     "adp-workforcenow",
		ExternalID: r.ItemID,
		Title:      r.RequisitionTitle,
		Company:    companySlug,
		Location:   location,
		// No structured remote/onsite field in this API either —
		// unknown and shown, flagged, never silently dropped (same
		// policy as every other adapter's unclassifiable case).
		RemoteType: domain.RemoteTypeUnknown,
		// Always the real production host regardless of what base URL
		// this source was constructed with (tests point it at an
		// httptest server).
		URL: fmt.Sprintf(
			"%s/mascsr/default/mdf/recruitment/recruitment.html?cid=%s&ccId=%s&jobId=%s&lang=en_US",
			DefaultADPWorkforceNowBaseURL, url.QueryEscape(cid), url.QueryEscape(ccID), url.QueryEscape(externalJobID),
		),
	}
	// postDate has no timezone suffix ("2026-12-10T12:22:00") — not
	// RFC3339. Every sample observed was UTC.
	if t, err := time.Parse("2006-01-02T15:04:05", r.PostDate); err == nil {
		listing.PostedAt = t
	}
	return listing
}
