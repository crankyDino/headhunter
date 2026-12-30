package ingestion

import (
	"context"
	"fmt"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// SourceFactory builds a domain.Source for a given ATS platform name —
// the application layer's seam over infrastructure/ingestion.NewSource
// (ADR-0001: application never imports infrastructure directly).
type SourceFactory interface {
	NewSource(platform string) (domain.Source, error)
}

type companyLister interface {
	ListEnabled(ctx context.Context) ([]domain.SourceCompany, error)
}

type TriggerAllCommand struct{}

// CompanyResult is one company's outcome within a TriggerAllResponse.
// Error is empty on success — one company failing (bad adapter,
// network error, rate limit) never stops the rest from running.
type CompanyResult struct {
	Platform    string
	CompanySlug string
	Stored      int
	Flagged     int
	Error       string
}

type TriggerAllResponse struct {
	Results []CompanyResult
}

// TriggerAllHandler is the HTTP-triggerable equivalent of
// `cmd/ingest -all`: ingest every row in source_companies currently
// enabled. See infrastructure/ingestion.NewSource's doc comment — this
// is the "eventually a scheduled job" it anticipated, now reachable via
// POST /ingest (a dashboard button, not a cron — "verification before
// automation", see AGENTS.md).
type TriggerAllHandler struct {
	Companies companyLister
	Sources   SourceFactory
	Repo      domain.ListingRepository
	// Roles is optional, same as IngestCompanyHandler's field of the
	// same name — nil means skip Tier 1 tagging.
	Roles roleTagger
}

func (h TriggerAllHandler) Handle(ctx context.Context, _ TriggerAllCommand) (TriggerAllResponse, error) {
	companies, err := h.Companies.ListEnabled(ctx)
	if err != nil {
		return TriggerAllResponse{}, fmt.Errorf("ingestion: list enabled companies: %w", err)
	}

	resp := TriggerAllResponse{Results: make([]CompanyResult, 0, len(companies))}
	for _, c := range companies {
		result := CompanyResult{Platform: c.Platform, CompanySlug: c.CompanySlug}

		src, err := h.Sources.NewSource(c.Platform)
		if err != nil {
			result.Error = err.Error()
			resp.Results = append(resp.Results, result)
			continue
		}

		ingest := IngestCompanyHandler{Source: src, Repo: h.Repo, Roles: h.Roles}
		out, err := ingest.Handle(ctx, IngestCompanyCommand{CompanySlug: c.CompanySlug})
		if err != nil {
			result.Error = err.Error()
		} else {
			result.Stored = out.Stored
			result.Flagged = out.Flagged
		}
		resp.Results = append(resp.Results, result)
	}
	return resp, nil
}
