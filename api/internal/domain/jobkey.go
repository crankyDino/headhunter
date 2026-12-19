package domain

import (
	"regexp"
	"strings"
)

// nonAlphanumericPattern strips everything but letters, digits and
// whitespace before collapsing whitespace, so punctuation differences
// ("Acme Corp." vs "Acme Corp") don't produce different keys.
var nonAlphanumericPattern = regexp.MustCompile(`[^\p{L}\p{N}\s]+`)
var whitespacePattern = regexp.MustCompile(`\s+`)

// JobKey returns the canonical dedup key for a listing: a normalized
// company + title slug, borrowing the idea (not the code) from
// ai-job-search-dev/ai-job-search's job_key.py — see
// docs/specs/headhunter-v1.md. Two listings for the same role at the same
// company, seen via different source adapters, should produce the same
// key so they're stored once.
func JobKey(company, title string) string {
	return slugify(company) + "::" + slugify(title)
}

func slugify(s string) string {
	s = strings.ToLower(s)
	s = nonAlphanumericPattern.ReplaceAllString(s, "")
	s = whitespacePattern.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}
