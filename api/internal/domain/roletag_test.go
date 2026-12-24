package domain_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

func TestTagRoles_MatchesByLabelSubstring(t *testing.T) {
	roles := []domain.Role{
		{Slug: "backend-engineer", Label: "Backend Engineer"},
		{Slug: "frontend-engineer", Label: "Frontend Engineer"},
	}
	got := domain.TagRoles("Senior Backend Engineer (Go)", roles)
	assertSlugs(t, got, []string{"backend-engineer"})
}

func TestTagRoles_MatchesByAlias(t *testing.T) {
	roles := []domain.Role{
		{Slug: "devops-engineer", Label: "DevOps Engineer", Aliases: []string{"Site Reliability Engineer", "SRE"}},
	}
	got := domain.TagRoles("SRE II", roles)
	assertSlugs(t, got, []string{"devops-engineer"})
}

func TestTagRoles_CaseInsensitive(t *testing.T) {
	roles := []domain.Role{{Slug: "backend-engineer", Label: "Backend Engineer"}}
	got := domain.TagRoles("BACKEND ENGINEER", roles)
	assertSlugs(t, got, []string{"backend-engineer"})
}

func TestTagRoles_MatchesMultipleRoles(t *testing.T) {
	roles := []domain.Role{
		{Slug: "backend-engineer", Label: "Backend Engineer"},
		{Slug: "fullstack-engineer", Label: "Fullstack Engineer", Aliases: []string{"Full Stack Engineer"}},
	}
	got := domain.TagRoles("Full Stack Engineer (Backend Engineer bias)", roles)
	assertSlugs(t, got, []string{"backend-engineer", "fullstack-engineer"})
}

func TestTagRoles_NoMatch_ReturnsEmpty(t *testing.T) {
	roles := []domain.Role{{Slug: "backend-engineer", Label: "Backend Engineer"}}
	got := domain.TagRoles("Warehouse Operations Manager", roles)
	if len(got) != 0 {
		t.Fatalf("got %v, want no matches", got)
	}
}

func TestTagRoles_WordBoundary_DoesNotMatchSubstringOfLongerWord(t *testing.T) {
	// "QA Engineer" shouldn't match a listing title containing
	// "qaengineering" as part of some unrelated compound word/typo —
	// real alias matching should respect word boundaries, not raw
	// substring containment, to avoid false positives like "ux" inside
	// "luxury" or "qa" inside "aqua".
	roles := []domain.Role{{Slug: "qa-engineer", Label: "QA Engineer", Aliases: []string{"QA"}}}
	got := domain.TagRoles("Aqua Park Lifeguard", roles)
	if len(got) != 0 {
		t.Fatalf("got %v, want no matches (word-boundary false positive on 'qa' inside 'aqua')", got)
	}
}

func assertSlugs(t *testing.T, got, want []string) {
	t.Helper()
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
