package ingestion

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// DefaultLeverBaseURL is Lever's real public Postings API host.
const DefaultLeverBaseURL = "https://api.lever.co"

// LeverSource implements domain.Source against Lever's public,
// unauthenticated Postings API (?mode=json), same no-ToS-ambiguity
// standing as Greenhouse's Job Board API.
type LeverSource struct {
	baseURL string
	client  *http.Client
}

func NewLeverSource(baseURL string, client *http.Client) *LeverSource {
	return &LeverSource{baseURL: baseURL, client: client}
}

var _ domain.Source = (*LeverSource)(nil)

type leverPosting struct {
	ID         string `json:"id"`
	Text       string `json:"text"`
	Categories struct {
		Location string `json:"location"`
	} `json:"categories"`
	WorkplaceType    string `json:"workplaceType"`
	CreatedAt        int64  `json:"createdAt"`
	DescriptionPlain string `json:"descriptionPlain"`
	HostedURL        string `json:"hostedUrl"`
}

func (s *LeverSource) FetchListings(ctx context.Context, companySlug string) ([]domain.Listing, error) {
	fetchURL := fmt.Sprintf("%s/v0/postings/%s?mode=json", s.baseURL, url.PathEscape(companySlug))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fetchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("ingestion: build lever request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ingestion: fetch lever listings for %q: %w", companySlug, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ingestion: lever returned status %d for company %q", resp.StatusCode, companySlug)
	}

	body := new(bytes.Buffer)
	if _, err := body.ReadFrom(resp.Body); err != nil {
		return nil, fmt.Errorf("ingestion: read lever response for %q: %w", companySlug, err)
	}

	var postings []leverPosting
	if err := json.Unmarshal(sanitizeJSONControlChars(body.Bytes()), &postings); err != nil {
		return nil, fmt.Errorf("ingestion: decode lever response for %q: %w", companySlug, err)
	}

	listings := make([]domain.Listing, 0, len(postings))
	for _, p := range postings {
		listings = append(listings, leverPostingToListing(p, companySlug))
	}
	return listings, nil
}

func leverPostingToListing(p leverPosting, companySlug string) domain.Listing {
	listing := domain.Listing{
		Source:      "lever",
		ExternalID:  p.ID,
		Title:       p.Text,
		Company:     companySlug,
		Location:    p.Categories.Location,
		RemoteType:  leverWorkplaceTypeToRemoteType(p.WorkplaceType),
		Description: p.DescriptionPlain,
		URL:         p.HostedURL,
	}
	if p.CreatedAt > 0 {
		listing.PostedAt = time.UnixMilli(p.CreatedAt)
	}
	return listing
}

// leverWorkplaceTypeToRemoteType maps Lever's structured workplaceType
// field, which (unlike Greenhouse) explicitly distinguishes
// remote/hybrid/onsite — no text heuristic needed.
func leverWorkplaceTypeToRemoteType(workplaceType string) domain.RemoteType {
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

// sanitizeJSONControlChars replaces raw ASCII control characters
// (bytes < 0x20, excluding the JSON-insignificant whitespace bytes
// themselves which are harmless either way) with a space. Lever's API
// has been observed emitting literal unescaped control characters (e.g.
// a raw newline meant to be "\n") inside string values — invalid per
// strict JSON, and Go's encoding/json rejects it outright. Collapsing to
// a space is lossy only in the sense that an accidental embedded newline
// becomes a space in free text, which is an acceptable trade-off for
// descriptions that go through the integrity gate anyway.
func sanitizeJSONControlChars(data []byte) []byte {
	out := make([]byte, len(data))
	for i, b := range data {
		if b < 0x20 {
			out[i] = ' '
		} else {
			out[i] = b
		}
	}
	return out
}
