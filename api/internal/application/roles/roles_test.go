package roles_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/application/roles"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeRoleLister struct {
	roles []domain.Role
	err   error
}

func (f fakeRoleLister) ListAll(context.Context) ([]domain.Role, error) {
	return f.roles, f.err
}

func TestListRolesHandler_ReturnsTaxonomy(t *testing.T) {
	h := roles.ListRolesHandler{Roles: fakeRoleLister{roles: []domain.Role{
		{Slug: "backend-engineer", Label: "Backend Engineer"},
		{Slug: "frontend-engineer", Label: "Frontend Engineer"},
	}}}

	resp, err := h.Handle(context.Background(), roles.ListRolesQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Roles) != 2 {
		t.Fatalf("got %d roles, want 2", len(resp.Roles))
	}
}

func TestSuggestRolesHandler_MatchesFreeTextAgainstTaxonomy(t *testing.T) {
	h := roles.SuggestRolesHandler{Roles: fakeRoleLister{roles: []domain.Role{
		{Slug: "backend-engineer", Label: "Backend Engineer", Aliases: []string{"backend developer"}},
		{Slug: "frontend-engineer", Label: "Frontend Engineer"},
	}}}

	resp, err := h.Handle(context.Background(), roles.SuggestRolesQuery{FreeText: "Senior Backend Developer, remote"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Roles) != 1 || resp.Roles[0].Slug != "backend-engineer" {
		t.Fatalf("got %+v, want exactly backend-engineer matched via its alias", resp.Roles)
	}
}

func TestSuggestRolesHandler_NoMatch_ReturnsEmptyNotError(t *testing.T) {
	h := roles.SuggestRolesHandler{Roles: fakeRoleLister{roles: []domain.Role{
		{Slug: "backend-engineer", Label: "Backend Engineer"},
	}}}

	resp, err := h.Handle(context.Background(), roles.SuggestRolesQuery{FreeText: "Executive Pastry Chef"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Roles) != 0 {
		t.Fatalf("got %+v, want no matches (not an error — the user just picks none or we fall through to free text)", resp.Roles)
	}
}

func TestSuggestRolesHandler_RepositoryError_Propagates(t *testing.T) {
	wantErr := context.DeadlineExceeded
	h := roles.SuggestRolesHandler{Roles: fakeRoleLister{err: wantErr}}

	_, err := h.Handle(context.Background(), roles.SuggestRolesQuery{FreeText: "anything"})
	if err != wantErr {
		t.Fatalf("got %v, want %v", err, wantErr)
	}
}
