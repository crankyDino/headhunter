package domain_test

import (
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

func baseCV() domain.CV {
	return domain.CV{
		Label:   "Master CV",
		Summary: "Backend engineer with 8 years of experience.",
		Experience: []domain.ExperienceEntry{
			{Employer: "Acme Corp", Title: "Senior Engineer", StartDate: "2020", EndDate: "2024", Bullets: []string{
				"Built a payments service", "Led a team of 4",
			}},
			{Employer: "Globex", Title: "Engineer", StartDate: "2018", EndDate: "2020", Bullets: []string{
				"Maintained a monolith",
			}},
		},
		Education: []domain.EducationEntry{{Institution: "State U", Degree: "BSc", Field: "CS", StartDate: "2014", EndDate: "2018"}},
		Skills:    []string{"Go", "Postgres", "Kubernetes"},
	}
}

func TestValidateTailoredCV_ReorderedBulletsAndSkills_IsValid(t *testing.T) {
	src := baseCV()
	tailored := src
	// Reorder bullets within an entry, and reorder/trim skills — both allowed.
	tailored.Experience = []domain.ExperienceEntry{
		{Employer: "Acme Corp", Title: "Senior Engineer", StartDate: "2020", EndDate: "2024", Bullets: []string{
			"Led a team of 4", "Built a payments service",
		}},
		src.Experience[1],
	}
	tailored.Skills = []string{"Kubernetes", "Go"}

	if err := domain.ValidateTailoredCV(src, tailored); err != nil {
		t.Fatalf("expected reorder/trim to be valid, got: %v", err)
	}
}

func TestValidateTailoredCV_RewordedBulletText_IsValid(t *testing.T) {
	src := baseCV()
	tailored := src
	tailored.Experience = []domain.ExperienceEntry{
		{Employer: "Acme Corp", Title: "Senior Engineer", StartDate: "2020", EndDate: "2024", Bullets: []string{
			"Designed and shipped a payments platform", "Managed a 4-person engineering team",
		}},
		src.Experience[1],
	}

	if err := domain.ValidateTailoredCV(src, tailored); err != nil {
		t.Fatalf("expected reworded bullet text to be valid (no new employer/title/skill), got: %v", err)
	}
}

func TestValidateTailoredCV_InventedEmployer_Rejected(t *testing.T) {
	src := baseCV()
	tailored := src
	tailored.Experience = append(append([]domain.ExperienceEntry{}, src.Experience...), domain.ExperienceEntry{
		Employer: "Initech", Title: "Consultant", StartDate: "2024", EndDate: "2025",
	})

	err := domain.ValidateTailoredCV(src, tailored)
	if err == nil {
		t.Fatal("expected an error for an invented employer not in the source CV")
	}
}

func TestValidateTailoredCV_InventedSkill_Rejected(t *testing.T) {
	src := baseCV()
	tailored := src
	tailored.Skills = append(append([]string{}, src.Skills...), "Rust")

	err := domain.ValidateTailoredCV(src, tailored)
	if err == nil {
		t.Fatal("expected an error for an invented skill not in the source CV")
	}
}

func TestValidateTailoredCV_InventedDegree_Rejected(t *testing.T) {
	src := baseCV()
	tailored := src
	tailored.Education = append(append([]domain.EducationEntry{}, src.Education...), domain.EducationEntry{
		Institution: "Fake University", Degree: "PhD", Field: "CS",
	})

	err := domain.ValidateTailoredCV(src, tailored)
	if err == nil {
		t.Fatal("expected an error for an invented degree not in the source CV")
	}
}

func TestValidateTailoredCV_ChangedDates_Rejected(t *testing.T) {
	src := baseCV()
	tailored := src
	tailored.Experience = append([]domain.ExperienceEntry{}, src.Experience...)
	tailored.Experience[0].EndDate = "2026" // extending employment dates is inventing, not rewording

	err := domain.ValidateTailoredCV(src, tailored)
	if err == nil {
		t.Fatal("expected an error for a changed employment date")
	}
}

func TestValidateTailoredCV_DroppedRealEmployer_IsValid(t *testing.T) {
	// Omitting an entry entirely (choosing not to include it) is fine —
	// the rule is "never invent", not "never omit".
	src := baseCV()
	tailored := src
	tailored.Experience = []domain.ExperienceEntry{src.Experience[0]}

	if err := domain.ValidateTailoredCV(src, tailored); err != nil {
		t.Fatalf("expected omitting a real entry to be valid, got: %v", err)
	}
}
