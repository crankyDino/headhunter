package domain_test

import (
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

func intPtr(n int) *int { return &n }

func baseListing() domain.Listing {
	return domain.Listing{
		Title:       "Senior Go Engineer",
		Company:     "Acme Corp",
		Location:    "Cape Town, South Africa",
		RemoteType:  domain.RemoteTypeRemote,
		Description: "We need a Go engineer with Postgres experience.",
		RoleSlugs:   []string{"backend-engineer"},
	}
}

func TestEvaluateMatch_EmptyProfile_MatchesEverythingUnflagged(t *testing.T) {
	result := domain.EvaluateMatch(domain.SearchProfile{}, baseListing())
	if !result.Matches {
		t.Fatalf("expected an empty profile to match everything, got %+v", result)
	}
	if result.SalaryFlagged {
		t.Fatalf("expected no salary flag with no MinSalary filter, got %+v", result)
	}
}

func TestEvaluateMatch_RoleFilter_NoOverlap_Excludes(t *testing.T) {
	profile := domain.SearchProfile{RoleSlugs: []string{"data-scientist"}}
	result := domain.EvaluateMatch(profile, baseListing())
	if result.Matches {
		t.Fatalf("expected no match: listing is tagged backend-engineer, profile wants data-scientist")
	}
}

func TestEvaluateMatch_RoleFilter_Overlap_Includes(t *testing.T) {
	profile := domain.SearchProfile{RoleSlugs: []string{"data-scientist", "backend-engineer"}}
	result := domain.EvaluateMatch(profile, baseListing())
	if !result.Matches {
		t.Fatalf("expected a match: backend-engineer is in both sets")
	}
}

func TestEvaluateMatch_LocationFilter_NoMatch_Excludes(t *testing.T) {
	profile := domain.SearchProfile{Location: "Johannesburg"}
	result := domain.EvaluateMatch(profile, baseListing())
	if result.Matches {
		t.Fatalf("expected no match: listing is in Cape Town, profile wants Johannesburg")
	}
}

func TestEvaluateMatch_LocationFilter_CaseInsensitiveSubstring_Includes(t *testing.T) {
	profile := domain.SearchProfile{Location: "cape town"}
	result := domain.EvaluateMatch(profile, baseListing())
	if !result.Matches {
		t.Fatalf("expected a match: case-insensitive substring of listing location")
	}
}

func TestEvaluateMatch_RemoteTypeFilter_NotInSet_Excludes(t *testing.T) {
	profile := domain.SearchProfile{RemoteTypes: []domain.RemoteType{domain.RemoteTypeOnsite}}
	result := domain.EvaluateMatch(profile, baseListing())
	if result.Matches {
		t.Fatalf("expected no match: listing is remote, profile wants onsite only")
	}
}

func TestEvaluateMatch_RemoteTypeFilter_InSet_Includes(t *testing.T) {
	profile := domain.SearchProfile{RemoteTypes: []domain.RemoteType{domain.RemoteTypeRemote, domain.RemoteTypeHybrid}}
	result := domain.EvaluateMatch(profile, baseListing())
	if !result.Matches {
		t.Fatalf("expected a match: remote is in the allowed set")
	}
}

func TestEvaluateMatch_KeywordFilter_NoneFound_Excludes(t *testing.T) {
	profile := domain.SearchProfile{Keywords: []string{"kubernetes", "rust"}}
	result := domain.EvaluateMatch(profile, baseListing())
	if result.Matches {
		t.Fatalf("expected no match: neither keyword appears in title or description")
	}
}

func TestEvaluateMatch_KeywordFilter_FoundInDescription_Includes(t *testing.T) {
	profile := domain.SearchProfile{Keywords: []string{"kubernetes", "postgres"}}
	result := domain.EvaluateMatch(profile, baseListing())
	if !result.Matches {
		t.Fatalf("expected a match: 'postgres' appears in the description, case-insensitively")
	}
}

func TestEvaluateMatch_Exclusion_Found_ExcludesEvenIfOtherwiseMatching(t *testing.T) {
	profile := domain.SearchProfile{
		RoleSlugs:  []string{"backend-engineer"},
		Exclusions: []string{"Postgres"},
	}
	result := domain.EvaluateMatch(profile, baseListing())
	if result.Matches {
		t.Fatalf("expected the exclusion to override an otherwise matching role filter")
	}
}

func TestEvaluateMatch_MinSalary_ListingHasNoSalary_FlagsButIncludes(t *testing.T) {
	profile := domain.SearchProfile{MinSalary: intPtr(50000)}
	result := domain.EvaluateMatch(profile, baseListing())
	if !result.Matches {
		t.Fatalf("expected a listing with no stated salary to still be included (flag, don't exclude)")
	}
	if !result.SalaryFlagged {
		t.Fatalf("expected SalaryFlagged=true for a listing with no stated salary under a min-salary filter")
	}
}

func TestEvaluateMatch_MinSalary_BelowThreshold_Excludes(t *testing.T) {
	listing := baseListing()
	listing.SalaryMax = intPtr(40000)
	profile := domain.SearchProfile{MinSalary: intPtr(50000)}

	result := domain.EvaluateMatch(profile, listing)
	if result.Matches {
		t.Fatalf("expected exclusion: listing's max salary 40000 is below the profile's minimum 50000")
	}
}

func TestEvaluateMatch_MinSalary_AtOrAboveThreshold_IncludesUnflagged(t *testing.T) {
	listing := baseListing()
	listing.SalaryMax = intPtr(60000)
	profile := domain.SearchProfile{MinSalary: intPtr(50000)}

	result := domain.EvaluateMatch(profile, listing)
	if !result.Matches {
		t.Fatalf("expected a match: listing's max salary meets the profile's minimum")
	}
	if result.SalaryFlagged {
		t.Fatalf("expected no salary flag: the listing does state a salary")
	}
}
