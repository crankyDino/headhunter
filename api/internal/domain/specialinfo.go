package domain

import (
	"regexp"
	"strings"
)

// saIDNumberPattern matches a bare 13-digit South African ID number. This is
// a coarse proxy (it doesn't validate the Luhn-style checksum or the
// embedded date of birth) deliberately biased toward false positives: a
// missed real ID number is worse than an extra warning the user can dismiss.
var saIDNumberPattern = regexp.MustCompile(`\b\d{13}\b`)

type specialInfoCategory struct {
	warning  string
	keywords []string
}

// specialInfoCategories covers the categories named in the spec's
// Compliance section: race/EE status, health/disability, religion, and
// criminal record. Keyword matching is intentionally simple and
// over-inclusive — this feeds a user-facing warning with a strip option,
// not an automatic deletion, so a false positive costs a dismissed warning
// rather than lost data.
var specialInfoCategories = []specialInfoCategory{
	{
		warning:  "possible race/EE (employment equity) status",
		keywords: []string{"ee status", "employment equity", "race:", "african", "coloured", "indian", "white race"},
	},
	{
		warning:  "possible health/disability information",
		keywords: []string{"disability", "disabled", "medical condition", "wheelchair", "chronic illness"},
	},
	{
		warning:  "possible religion information",
		keywords: []string{"religion", "christian", "muslim", "hindu", "jewish", "atheist", "religious affiliation"},
	},
	{
		warning:  "possible criminal record information",
		keywords: []string{"criminal record", "conviction", "convicted", "prior offence"},
	},
}

// DetectSpecialInfo scans free text for patterns that look like South
// African special personal information (POPIA s26-33) / special category
// data (GDPR Art. 9): ID numbers, race/EE status, health, religion, and
// criminal record. It returns a human-readable warning per category found,
// or an empty slice for clean text. See the spec's Compliance section and
// AGENTS.md rule 4 — this backs the upload-time warning + strip option, not
// an automated deletion.
func DetectSpecialInfo(text string) []string {
	var warnings []string

	if saIDNumberPattern.MatchString(text) {
		warnings = append(warnings, "possible South African ID number found")
	}

	for _, cat := range specialInfoCategories {
		if containsAnyKeyword(text, cat.keywords) {
			warnings = append(warnings, cat.warning)
		}
	}

	return warnings
}

func containsAnyKeyword(text string, keywords []string) bool {
	lowerText := strings.ToLower(text)
	for _, kw := range keywords {
		if strings.Contains(lowerText, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}
