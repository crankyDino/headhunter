package domain

import (
	"context"
	"fmt"
)

// CVTailor is the seam for the LLM-backed tailoring call — a true
// edge, mocked in tests rather than hit for real, same as
// AlignmentScorer. Every implementation must run the CV through
// StripForLLM before it reaches a prompt (AGENTS.md rule 4) and must
// run its output through ValidateTailoredCV before returning it —
// never trust the model's output to have honored "don't invent"
// unchecked.
type CVTailor interface {
	TailorCV(ctx context.Context, cv CV, listing Listing) (CV, error)
}

// ValidateTailoredCV enforces the spec's core tailoring guarantee: the
// agent may only reorder or reword existing CV data, never invent
// anything. "Reword" covers free text (Summary, bullet text) — those
// are never checked against the source verbatim. "Reorder/omit" covers
// which real entries appear and in what order. What's checked is
// structural facts that must never be invented: an experience entry's
// (Employer, Title, StartDate, EndDate), an education entry's
// (Institution, Degree, Field, StartDate, EndDate), and skills — each
// must exactly match an entry present in the source CV. Omitting a
// real entry is always fine; adding one that doesn't exist in the
// source, or changing one of these fields on an existing entry
// (e.g. stretching employment dates), is never fine.
func ValidateTailoredCV(source, tailored CV) error {
	allowedExperience := make(map[experienceKey]bool, len(source.Experience))
	for _, e := range source.Experience {
		allowedExperience[experienceKeyOf(e)] = true
	}
	for _, e := range tailored.Experience {
		if !allowedExperience[experienceKeyOf(e)] {
			return fmt.Errorf("domain: tailored CV invents or alters an experience entry not in the source CV: %s at %s (%s-%s)",
				e.Title, e.Employer, e.StartDate, e.EndDate)
		}
	}

	allowedEducation := make(map[educationKey]bool, len(source.Education))
	for _, e := range source.Education {
		allowedEducation[educationKeyOf(e)] = true
	}
	for _, e := range tailored.Education {
		if !allowedEducation[educationKeyOf(e)] {
			return fmt.Errorf("domain: tailored CV invents or alters an education entry not in the source CV: %s at %s (%s-%s)",
				e.Degree, e.Institution, e.StartDate, e.EndDate)
		}
	}

	allowedSkills := make(map[string]bool, len(source.Skills))
	for _, s := range source.Skills {
		allowedSkills[s] = true
	}
	for _, s := range tailored.Skills {
		if !allowedSkills[s] {
			return fmt.Errorf("domain: tailored CV invents a skill not in the source CV: %q", s)
		}
	}

	return nil
}

type experienceKey struct {
	Employer, Title, StartDate, EndDate string
}

func experienceKeyOf(e ExperienceEntry) experienceKey {
	return experienceKey{e.Employer, e.Title, e.StartDate, e.EndDate}
}

type educationKey struct {
	Institution, Degree, Field, StartDate, EndDate string
}

func educationKeyOf(e EducationEntry) educationKey {
	return educationKey(e)
}
