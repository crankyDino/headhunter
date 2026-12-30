// Package sourcecompany holds the read-side use case for the
// source_companies registry — "what's configured to be ingested",
// as opposed to application/ingestion's "go ingest it" use case.
package sourcecompany

import (
	"context"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type companyLister interface {
	List(ctx context.Context) ([]domain.SourceCompany, error)
}

type ListQuery struct{}

type ListResponse struct {
	Companies []domain.SourceCompany
}

// ListHandler lists every configured company, enabled or not — for the
// "what sources are configured" overview (GET /source-companies).
type ListHandler struct {
	Companies companyLister
}

func (h ListHandler) Handle(ctx context.Context, _ ListQuery) (ListResponse, error) {
	all, err := h.Companies.List(ctx)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Companies: all}, nil
}
