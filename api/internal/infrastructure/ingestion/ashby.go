package ingestion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// DefaultAshbyBaseURL is Ashby's real public Job Board API host.
const DefaultAshbyBaseURL = "https://api.ashbyhq.com"

// AshbySource implements domain.Source against Ashby's public,
// unauthenticated Job Board API, same no-ToS-ambiguity standing as
// Greenhouse/Lever.
type AshbySource struct {
	baseURL string
	client  *http.Client
}

func NewAshbySource(baseURL string, client *http.Client) *AshbySource {
	return &AshbySource{baseURL: baseURL, client: client}
}

var _ domain.Source = (*AshbySource)(nil)

type ashbyJobsResponse struct {
	Jobs []ashbyJob `json:"jobs"`
}

type ashbyJob struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Location         string `json:"location"`
	PublishedAt      string `json:"publishedAt"`
	WorkplaceType    string `json:"workplaceType"`
	JobURL           string `json:"jobUrl"`
	DescriptionPlain string `json:"descriptionPlain"`
}

func (s *AshbySource) FetchListings(ctx context.Context, companySlug string) ([]domain.Listing, error) {
	fetchURL := fmt.Sprintf("%s/posting-api/job-board/%s", s.baseURL, companySlug)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ingestion: build ashby request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ingestion: fetch ashby listings for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ingestion: ashby returned status %d for company %q", resp.StatusCode, companySlug)
	}

	var parsed ashbyJobsResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("ingestion: decode ashby response for %q: %w", companySlug, err)
	}

	listings := make([]domain.Listing, 0, len(parsed.Jobs))
	for _, job := range parsed.Jobs {
		listings = append(listings, ashbyJobToListing(job, companySlug))
	}
	return listings, nil
}

func ashbyJobToListing(job ashbyJob, companySlug string) domain.Listing {
	listing := domain.Listing{
		Source:      "ashby",
		ExternalID:  job.ID,
		Title:       job.Title,
		Company:     companySlug,
		Location:    job.Location,
		RemoteType:  ashbyWorkplaceTypeToRemoteType(job.WorkplaceType),
		Description: job.DescriptionPlain,
		URL:         job.JobURL,
	}
	if t, err := time.Parse(time.RFC3339, job.PublishedAt); err == nil {
		listing.PostedAt = t
	}
	return listing
}

// ashbyWorkplaceTypeToRemoteType maps Ashby's structured workplaceType
// field ("Remote"/"Hybrid"/"Onsite") — no text heuristic needed.
func ashbyWorkplaceTypeToRemoteType(workplaceType string) domain.RemoteType {
	switch strings.ToLower(workplaceType) {
	case "remote":
		return domain.RemoteTypeRemote
	case "hybrid":
		return domain.RemoteTypeHybrid
	case "onsite", "on-site":
		return domain.RemoteTypeOnsite
	default:
		return domain.RemoteTypeUnknown
	}
}
