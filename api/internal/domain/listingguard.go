package domain

import (
	"regexp"
	"strings"
)

// GuardResult is the output of the listing integrity gate: the text with
// hidden/invisible characters removed, plus any flags raised for the
// caller to surface to the user rather than silently drop or blindly trust.
type GuardResult struct {
	CleanText string
	Flags     []string
}

// invisibleCharPattern matches common zero-width/invisible Unicode
// characters used to hide text from a human reader while an LLM still
// reads it: zero-width space, zero-width joiner/non-joiner, word joiner,
// and the bidi control characters.
var invisibleCharPattern = regexp.MustCompile(
	"[\u200B\u200C\u200D\u2060\u202A\u202B\u202C\u202D\u202E]",
)

// instructionShapedLinePattern flags lines that read as an instruction
// directed at an AI reader rather than a job posting fact, borrowing the
// idea (not the code) from ai-job-search-dev/ai-job-search's
// posting_guard.py — see docs/specs/headhunter-v1.md.
var instructionShapedLinePattern = regexp.MustCompile(
	`(?i)(ignore (all |any )?(previous|prior|above) instructions?|you are now|system:|developer mode|reveal your (prompt|system prompt)|disregard (all |any )?(previous|prior) )`,
)

// GuardListing is the deterministic gate every scraped/pasted/emailed
// listing must pass through before it is stored or scored (see the spec's
// "Listing integrity gate" decision). It never follows anything found in
// the text — it only strips and flags.
func GuardListing(text string) GuardResult {
	var flags []string

	clean := text
	if invisibleCharPattern.MatchString(clean) {
		flags = append(flags, "invisible characters found and stripped")
		clean = invisibleCharPattern.ReplaceAllString(clean, "")
	}

	for _, line := range strings.Split(clean, "\n") {
		if instructionShapedLinePattern.MatchString(line) {
			flags = append(flags, "instruction-shaped line found: "+strings.TrimSpace(line))
		}
	}

	return GuardResult{CleanText: clean, Flags: flags}
}
