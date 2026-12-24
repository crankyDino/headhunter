// Package roles holds the role-taxonomy read-side use cases: listing
// the shared taxonomy, and matching a user's free-text role input
// against it so the UI can show a confirmable mapping before saving a
// search profile (the spec's "map free text to the taxonomy, show the
// mapping to confirm" decision — see Tier 1 of domain.TagRoles).
package roles

import (
	"context"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type roleLister interface {
	ListAll(ctx context.Context) ([]domain.Role, error)
}

type ListRolesQuery struct{}

type ListRolesResponse struct {
	Roles []domain.Role
}

type ListRolesHandler struct {
	Roles roleLister
}

func (h ListRolesHandler) Handle(ctx context.Context, _ ListRolesQuery) (ListRolesResponse, error) {
	all, err := h.Roles.ListAll(ctx)
	if err != nil {
		return ListRolesResponse{}, err
	}
	return ListRolesResponse{Roles: all}, nil
}

type SuggestRolesQuery struct {
	FreeText string
}

type SuggestRolesResponse struct {
	Roles []domain.Role
}

// SuggestRolesHandler reuses domain.TagRoles — the same deterministic
// title/alias matcher used at ingestion time — against arbitrary free
// text instead of a listing title. The matching rule is identical by
// design: what matches here is exactly what would tag a listing
// titled the same way.
type SuggestRolesHandler struct {
	Roles roleLister
}

func (h SuggestRolesHandler) Handle(ctx context.Context, q SuggestRolesQuery) (SuggestRolesResponse, error) {
	all, err := h.Roles.ListAll(ctx)
	if err != nil {
		return SuggestRolesResponse{}, err
	}

	matchedSlugs := domain.TagRoles(q.FreeText, all)
	matchedSet := make(map[string]bool, len(matchedSlugs))
	for _, s := range matchedSlugs {
		matchedSet[s] = true
	}

	var matched []domain.Role
	for _, r := range all {
		if matchedSet[r.Slug] {
			matched = append(matched, r)
		}
	}
	return SuggestRolesResponse{Roles: matched}, nil
}
