// Package account holds account-level use cases (data export, deletion,
// pause) — see the spec's data subject rights section
// (GDPR Art. 15/17/20, POPIA s23/s24).
package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type cvLister interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.CV, error)
}

type searchProfileLister interface {
	List(ctx context.Context, userID uuid.UUID) ([]domain.SearchProfile, error)
}

type ExportDataQuery struct {
	UserID uuid.UUID
}

// ExportDataResponse is every piece of personal data this endpoint
// knows about for the user — GDPR Art. 15/20, POPIA s23's
// access/export right. Extend this as new user-owned data is added
// (e.g. tailored CVs, applications), never leave something out
// silently.
type ExportDataResponse struct {
	CVs            []domain.CV
	SearchProfiles []domain.SearchProfile
}

type ExportDataHandler struct {
	CVs            cvLister
	SearchProfiles searchProfileLister
}

func (h ExportDataHandler) Handle(ctx context.Context, q ExportDataQuery) (ExportDataResponse, error) {
	cvs, err := h.CVs.List(ctx, q.UserID)
	if err != nil {
		return ExportDataResponse{}, err
	}
	profiles, err := h.SearchProfiles.List(ctx, q.UserID)
	if err != nil {
		return ExportDataResponse{}, err
	}
	return ExportDataResponse{CVs: cvs, SearchProfiles: profiles}, nil
}
