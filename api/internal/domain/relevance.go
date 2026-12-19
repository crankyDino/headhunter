package domain

import "strings"

// MatchResult is the outcome of evaluating one SearchProfile against one
// Listing.
type MatchResult struct {
	// Matches is false if the listing is excluded from this profile's feed
	// for any reason. A false Matches means: never shown, never scored,
	// never counted for this profile (see the spec's non-negotiable).
	Matches bool
	// SalaryFlagged is true when the profile has a MinSalary filter and
	// the listing states no salary at all. Per the spec's explicit
	// decision, this never excludes the listing — only flags it so the UI
	// can show the gap instead of silently hiding or silently including.
	SalaryFlagged bool
	// Reasons lists which filters excluded the listing, for debugging and
	// for showing users why something isn't in their feed. Empty when
	// Matches is true.
	Reasons []string
}

// EvaluateMatch decides whether listing belongs in the feed produced by
// profile. It is a pure function — no I/O, no side effects — so the
// relevance filter is unit-testable without a database and the rule set
// lives in exactly one place.
func EvaluateMatch(profile SearchProfile, listing Listing) MatchResult {
	var reasons []string

	if len(profile.RoleSlugs) > 0 && !anyStringOverlap(profile.RoleSlugs, listing.RoleSlugs) {
		reasons = append(reasons, "role filter: no overlap with listing's tagged roles")
	}

	if profile.Location != "" && !containsFold(listing.Location, profile.Location) {
		reasons = append(reasons, "location filter: listing location does not match")
	}

	if len(profile.RemoteTypes) > 0 && !remoteTypeIn(listing.RemoteType, profile.RemoteTypes) {
		reasons = append(reasons, "remote-type filter: listing's remote type is not in the allowed set")
	}

	haystack := strings.ToLower(listing.Title + " " + listing.Description)

	if len(profile.Keywords) > 0 && !anySubstringFold(haystack, profile.Keywords) {
		reasons = append(reasons, "keyword filter: none of the profile's keywords appear in the listing")
	}

	if anySubstringFold(haystack, profile.Exclusions) {
		reasons = append(reasons, "exclusion filter: an excluded term appears in the listing")
	}

	salaryFlagged := false
	if profile.MinSalary != nil {
		best := bestStatedSalary(listing)
		switch {
		case best == nil:
			salaryFlagged = true
		case *best < *profile.MinSalary:
			reasons = append(reasons, "salary filter: listing's salary is below the profile's minimum")
		}
	}

	return MatchResult{
		Matches:       len(reasons) == 0,
		SalaryFlagged: salaryFlagged,
		Reasons:       reasons,
	}
}

// bestStatedSalary returns the most favorable salary figure a listing
// states (its max if given, else its min), or nil if the listing states
// neither.
func bestStatedSalary(listing Listing) *int {
	if listing.SalaryMax != nil {
		return listing.SalaryMax
	}
	return listing.SalaryMin
}

func anyStringOverlap(a, b []string) bool {
	set := make(map[string]struct{}, len(b))
	for _, s := range b {
		set[s] = struct{}{}
	}
	for _, s := range a {
		if _, ok := set[s]; ok {
			return true
		}
	}
	return false
}

func remoteTypeIn(t RemoteType, set []RemoteType) bool {
	for _, s := range set {
		if s == t {
			return true
		}
	}
	return false
}

func containsFold(haystack, needle string) bool {
	return strings.Contains(strings.ToLower(haystack), strings.ToLower(needle))
}

func anySubstringFold(lowerHaystack string, needles []string) bool {
	for _, n := range needles {
		if strings.Contains(lowerHaystack, strings.ToLower(n)) {
			return true
		}
	}
	return false
}
