package ingestion

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// NewSource builds the domain.Source for the named ATS platform, using
// each adapter's default production base URL. This is the one place that
// knows every adapter that exists — callers (cmd/ingest, and eventually
// a scheduled job once a manual run is proven useful) depend on
// domain.Source, never a concrete adapter type.
func NewSource(platform string, client *http.Client) (domain.Source, error) {
	switch strings.ToLower(platform) {
	case "greenhouse":
		return NewGreenhouseSource(DefaultGreenhouseBaseURL, client), nil
	case "lever":
		return NewLeverSource(DefaultLeverBaseURL, client), nil
	case "ashby":
		return NewAshbySource(DefaultAshbyBaseURL, client), nil
	case "workable":
		return NewWorkableSource(DefaultWorkableBaseURL, client), nil
	default:
		return nil, fmt.Errorf("ingestion: unknown platform %q (known: greenhouse, lever, ashby, workable)", platform)
	}
}
