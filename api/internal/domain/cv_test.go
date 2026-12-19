package domain_test

import (
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

func sampleCV() domain.CV {
	return domain.CV{
		Label: "Master",
		Contact: domain.Contact{
			Name:    "Ashley Example",
			Email:   "ashley@example.com",
			Phone:   "+27 82 123 4567",
			Address: "12 Main Road, Johannesburg",
		},
		Summary: "Software engineer with 8 years of experience.",
		Experience: []domain.ExperienceEntry{
			{Employer: "Acme Corp", Title: "Senior Engineer", Bullets: []string{"Built things."}},
		},
		Education: []domain.EducationEntry{
			{Institution: "University of Example", Degree: "BSc Computer Science"},
		},
		Skills: []string{"Go", "TypeScript"},
		References: []domain.Reference{
			{Name: "Jane Referee", Relationship: "Former manager", Contact: "jane@example.com"},
		},
	}
}

func TestStripForLLM_RemovesContactDetails(t *testing.T) {
	stripped := domain.StripForLLM(sampleCV())

	if stripped.Contact.Name != "" || stripped.Contact.Email != "" ||
		stripped.Contact.Phone != "" || stripped.Contact.Address != "" {
		t.Fatalf("expected all contact fields empty, got %+v", stripped.Contact)
	}
}

func TestStripForLLM_RemovesReferences(t *testing.T) {
	stripped := domain.StripForLLM(sampleCV())

	if len(stripped.References) != 0 {
		t.Fatalf("expected no references in the stripped CV, got %d", len(stripped.References))
	}
}

func TestStripForLLM_KeepsScoreableContent(t *testing.T) {
	stripped := domain.StripForLLM(sampleCV())

	if stripped.Summary == "" {
		t.Fatal("expected summary to survive stripping")
	}
	if len(stripped.Experience) != 1 || stripped.Experience[0].Employer != "Acme Corp" {
		t.Fatalf("expected experience to survive stripping, got %+v", stripped.Experience)
	}
	if len(stripped.Education) != 1 {
		t.Fatalf("expected education to survive stripping, got %+v", stripped.Education)
	}
	if len(stripped.Skills) != 2 {
		t.Fatalf("expected skills to survive stripping, got %+v", stripped.Skills)
	}
}

func TestStripForLLM_DoesNotMutateInput(t *testing.T) {
	original := sampleCV()
	_ = domain.StripForLLM(original)

	if original.Contact.Email != "ashley@example.com" {
		t.Fatal("StripForLLM must not mutate its input — the caller's original CV still has contact details")
	}
}

func TestStripForLLM_RedactsPIIFromFreeTextWithoutMutatingInput(t *testing.T) {
	original := domain.CV{
		Summary: "Call me on 082 123 4567.",
		Experience: []domain.ExperienceEntry{
			{Employer: "Acme", Bullets: []string{"Email vendor@example.com for details."}},
		},
	}

	stripped := domain.StripForLLM(original)

	if stripped.Summary == original.Summary {
		t.Fatalf("expected the phone number redacted from Summary, got unchanged: %q", stripped.Summary)
	}
	if stripped.Experience[0].Bullets[0] == original.Experience[0].Bullets[0] {
		t.Fatalf("expected the email redacted from the bullet, got unchanged: %q", stripped.Experience[0].Bullets[0])
	}

	if original.Summary != "Call me on 082 123 4567." {
		t.Fatal("StripForLLM must not mutate the original CV's Summary")
	}
	if original.Experience[0].Bullets[0] != "Email vendor@example.com for details." {
		t.Fatal("StripForLLM must not mutate the original CV's Experience bullets")
	}
}
