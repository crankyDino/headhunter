package domain

import "regexp"

// freeTextPIIPatterns catches contact details that leaked into prose
// (a user's own summary or bullet text) rather than the structured Contact
// field. Biased toward over-matching, same rationale as saIDNumberPattern
// in specialinfo.go: a missed real match is worse than an extra redaction.
var freeTextPIIPatterns = []*regexp.Regexp{
	regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`), // email
	regexp.MustCompile(`(\+27|0)[\s.-]?\d{2}[\s.-]?\d{3}[\s.-]?\d{4}`),   // SA phone
	saIDNumberPattern,
}

func redactFreeText(s string) string {
	for _, p := range freeTextPIIPatterns {
		s = p.ReplaceAllString(s, "[redacted]")
	}
	return s
}

// CV is the structured CV data model. It deliberately has no fields for
// special personal information (ID number, race/EE status, health,
// religion, criminal record) — see the spec's Compliance section and
// AGENTS.md rule 4. EE status, if a user insists on keeping it, is a
// separate consented field handled outside this type, never included here.
type CV struct {
	Label      string
	IsMaster   bool
	Contact    Contact
	Summary    string
	Experience []ExperienceEntry
	Education  []EducationEntry
	Skills     []string
	// References are optional, never scraped, used only to render the CV —
	// never sent to the LLM. See StripForLLM.
	References []Reference
}

// Contact holds identifying information. Every field here is stripped
// before the CV reaches the LLM (see StripForLLM) and before it's sent to
// any third party the user hasn't explicitly consented to.
type Contact struct {
	Name    string
	Email   string
	Phone   string
	Address string
}

type ExperienceEntry struct {
	Employer  string
	Title     string
	StartDate string
	EndDate   string
	Bullets   []string
}

type EducationEntry struct {
	Institution string
	Degree      string
	Field       string
	StartDate   string
	EndDate     string
}

// Reference holds a third party's contact details. These belong to someone
// else, not the CV's owner — optional, never scraped, used only to render
// the CV (see spec's Compliance section).
type Reference struct {
	Name         string
	Relationship string
	Contact      string
}

// StripForLLM returns a copy of cv with every field an LLM payload must
// never contain removed: contact details and third-party reference
// contacts. It does not mutate cv. This is the one chokepoint every
// LLM-bound CV payload must pass through — no other code path may build an
// LLM payload directly from a CV (see AGENTS.md rule 4).
func StripForLLM(cv CV) CV {
	stripped := cv
	stripped.Contact = Contact{}
	stripped.References = nil
	stripped.Summary = redactFreeText(cv.Summary)

	if cv.Experience != nil {
		experience := make([]ExperienceEntry, len(cv.Experience))
		for i, e := range cv.Experience {
			entry := e
			if e.Bullets != nil {
				bullets := make([]string, len(e.Bullets))
				for j, b := range e.Bullets {
					bullets[j] = redactFreeText(b)
				}
				entry.Bullets = bullets
			}
			experience[i] = entry
		}
		stripped.Experience = experience
	}

	return stripped
}
