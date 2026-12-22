package ingestion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// DefaultWorkableBaseURL is Workable's real public widget API host.
const DefaultWorkableBaseURL = "https://apply.workable.com"

// WorkableSource implements domain.Source against Workable's public,
// unauthenticated widget API, same no-ToS-ambiguity standing as the
// other adapters.
type WorkableSource struct {
	baseURL string
	client  *http.Client
}

func NewWorkableSource(baseURL string, client *http.Client) *WorkableSource {
	return &WorkableSource{baseURL: baseURL, client: client}
}

var _ domain.Source = (*WorkableSource)(nil)

type workableResponse struct {
	Jobs []workableJob `json:"jobs"`
}

type workableJob struct {
	Title         string `json:"title"`
	Shortcode     string `json:"shortcode"`
	Telecommuting bool   `json:"telecommuting"`
	URL           string `json:"url"`
	PublishedOn   string `json:"published_on"`
	Country       string `json:"country"`
	City          string `json:"city"`
	Description   string `json:"description"`
}

func (s *WorkableSource) FetchListings(ctx context.Context, companySlug string) ([]domain.Listing, error) {
	fetchURL := fmt.Sprintf("%s/api/v1/widget/accounts/%s?details=true", s.baseURL, companySlug)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ingestion: build workable request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ingestion: fetch workable listings for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ingestion: workable returned status %d for company %q", resp.StatusCode, companySlug)
	}

	body := new(bytes.Buffer)
	if _, err := body.ReadFrom(resp.Body); err != nil {
		return nil, fmt.Errorf("ingestion: read workable response for %q: %w", companySlug, err)
	}

	// Same quirk as Lever: Workable has been observed emitting literal
	// unescaped control characters inside string values.
	var parsed workableResponse
	if err := json.Unmarshal(sanitizeJSONControlChars(body.Bytes()), &parsed); err != nil {
		return nil, fmt.Errorf("ingestion: decode workable response for %q: %w", companySlug, err)
	}

	listings := make([]domain.Listing, 0, len(parsed.Jobs))
	for _, job := range parsed.Jobs {
		listings = append(listings, workableJobToListing(job, companySlug))
	}
	return listings, nil
}

func workableJobToListing(job workableJob, companySlug string) domain.Listing {
	listing := domain.Listing{
		Source:      "workable",
		ExternalID:  job.Shortcode,
		Title:       job.Title,
		Company:     companySlug,
		Location:    workableLocation(job.City, job.Country),
		RemoteType:  workableTelecommutingToRemoteType(job.Telecommuting),
		Description: job.Description,
		URL:         job.URL,
	}
	if t, err := time.Parse("2006-01-02", job.PublishedOn); err == nil {
		listing.PostedAt = t
	}
	return listing
}

// workableLocation joins city and country, skipping an empty city rather
// than producing a leading ", ".
func workableLocation(city, country string) string {
	parts := make([]string, 0, 2)
	if city != "" {
		parts = append(parts, city)
	}
	if country != "" {
		parts = append(parts, country)
	}
	return strings.Join(parts, ", ")
}

// workableTelecommutingToRemoteType maps Workable's structured boolean
// field. Workable has no hybrid distinction — false means onsite, not
// unknown, since the field is always present and meaningful (unlike
// Greenhouse's free-text location, which can genuinely give no signal).
func workableTelecommutingToRemoteType(telecommuting bool) domain.RemoteType {
	if telecommuting {
		return domain.RemoteTypeRemote
	}
	return domain.RemoteTypeOnsite
}
