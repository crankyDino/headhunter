// Package ingestion holds the Source adapters (domain.Source) — one per
// ATS platform (Greenhouse, Lever, Ashby, Workable, ...), covering every
// company on that platform for the cost of one adapter. See the spec's
// "Sources / ingestion" decision and "architecture consequence" note.
package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// DefaultGreenhouseBaseURL is Greenhouse's real public Job Board API host.
// Composition root passes this explicitly (ADR-0002: explicit constructor
// injection) — tests pass an httptest.Server URL instead.
const DefaultGreenhouseBaseURL = "https://boards-api.greenhouse.io"

// GreenhouseSource implements domain.Source against Greenhouse's public,
// unauthenticated Job Board API (no API key, no ToS ambiguity — this
// endpoint exists specifically so a company's careers page, or anyone
// else, can pull its own listings).
type GreenhouseSource struct {
	baseURL string
	client  *http.Client
}

// NewGreenhouseSource builds a GreenhouseSource against baseURL (use
// DefaultGreenhouseBaseURL in production) with the given HTTP client.
func NewGreenhouseSource(baseURL string, client *http.Client) *GreenhouseSource {
	return &GreenhouseSource{baseURL: baseURL, client: client}
}

var _ domain.Source = (*GreenhouseSource)(nil)

type greenhouseJobsResponse struct {
	Jobs []greenhouseJob `json:"jobs"`
}

type greenhouseJob struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	CompanyName string `json:"company_name"`
	AbsoluteURL string `json:"absolute_url"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
	FirstPublished      string  `json:"first_published"`
	ApplicationDeadline *string `json:"application_deadline"`
}

func (s *GreenhouseSource) FetchListings(ctx context.Context, companySlug string) ([]domain.Listing, error) {
	url := fmt.Sprintf("%s/v1/boards/%s/jobs", s.baseURL, companySlug)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("ingestion: build greenhouse request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ingestion: fetch greenhouse listings for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ingestion: greenhouse returned status %d for company %q", resp.StatusCode, companySlug)
	}

	var parsed greenhouseJobsResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("ingestion: decode greenhouse response for %q: %w", companySlug, err)
	}

	listings := make([]domain.Listing, 0, len(parsed.Jobs))
	for _, job := range parsed.Jobs {
		listings = append(listings, greenhouseJobToListing(job))
	}
	return listings, nil
}

func greenhouseJobToListing(job greenhouseJob) domain.Listing {
	listing := domain.Listing{
		Source:     "greenhouse",
		ExternalID: strconv.FormatInt(job.ID, 10),
		Title:      job.Title,
		Company:    job.CompanyName,
		Location:   job.Location.Name,
		RemoteType: inferRemoteTypeFromLocation(job.Location.Name),
		URL:        job.AbsoluteURL,
	}
	if t, err := time.Parse(time.RFC3339, job.FirstPublished); err == nil {
		listing.PostedAt = t
	}
	if job.ApplicationDeadline != nil {
		if d, err := time.Parse("2006-01-02", *job.ApplicationDeadline); err == nil {
			listing.ClosingDate = &d
		}
	}
	return listing
}

// inferRemoteTypeFromLocation is a best-effort heuristic: Greenhouse's
// list endpoint doesn't expose a structured remote/hybrid/onsite field,
// only free-text location names that often (not always) say "Remote".
// RemoteTypeUnknown is the honest default when the text gives no signal —
// never guess onsite/hybrid from absence of the word "remote".
func inferRemoteTypeFromLocation(location string) domain.RemoteType {
	if strings.Contains(strings.ToLower(location), "remote") {
		return domain.RemoteTypeRemote
	}
	return domain.RemoteTypeUnknown
}
