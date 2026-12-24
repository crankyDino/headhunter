package domain

import (
	"context"
	"errors"
	"regexp"

	"github.com/google/uuid"
)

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
	// ID is the persisted identity. Zero value (uuid.Nil) for a CV not yet
	// created — callers pass a CV without an ID to CVRepository.Create and
	// get one back with it populated.
	ID         uuid.UUID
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

// Sentinel errors CVRepository implementations must return so callers
// (mediator handlers, HTTP layer) can distinguish these cases from a
// generic failure without depending on infrastructure-specific error types.
var (
	// ErrCVNotFound is returned when no CV matches the given id AND userID
	// together — this covers both "doesn't exist" and "belongs to someone
	// else" identically, so a 404 never leaks whether a CV exists for
	// another user (see AGENTS.md rule 3).
	ErrCVNotFound = errors.New("domain: cv not found")
	// ErrCVLimitReached is returned when a user already has the maximum of
	// 1 master + 4 supplementary CVs (5 total) and attempts to create
	// another — see the spec's CV model decision.
	ErrCVLimitReached = errors.New("domain: cv limit reached (1 master + 4 supplementary)")
	// ErrMultipleMasterCVs is returned when a user already has a master CV
	// and attempts to create or mark a second one as master.
	ErrMultipleMasterCVs = errors.New("domain: user already has a master cv")
)

// CVRepository is the seam infrastructure implements and application use
// cases depend on (via this interface, never the concrete type — see
// ADR-0001). Every method takes userID explicitly: the service role
// connection bypasses RLS, so this is the only thing standing between one
// user's CVs and another's (ADR-0003, AGENTS.md rule 3).
type CVRepository interface {
	Create(ctx context.Context, userID uuid.UUID, cv CV) (CV, error)
	Get(ctx context.Context, userID, id uuid.UUID) (CV, error)
	List(ctx context.Context, userID uuid.UUID) ([]CV, error)
	UpdateLabel(ctx context.Context, userID, id uuid.UUID, label string) (CV, error)
	// UpdateContent replaces everything about a CV except its id/label/
	// is_master (Contact, Summary, Experience, Education, Skills,
	// References) — this is how a user enters/edits their actual CV
	// content after creating the CV shell.
	UpdateContent(ctx context.Context, userID, id uuid.UUID, cv CV) (CV, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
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
