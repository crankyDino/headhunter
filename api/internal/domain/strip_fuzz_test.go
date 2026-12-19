package domain_test

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

var (
	emailPattern = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	phonePattern = regexp.MustCompile(`(\+27|0)[\s.-]?\d{2}[\s.-]?\d{3}[\s.-]?\d{4}`)
	saIDPattern  = regexp.MustCompile(`\b\d{13}\b`)
)

// adversarialCVs are fixtures where PII has leaked into free-text fields
// rather than the structured Contact/References fields — the realistic way
// a user's own writing (or a copy-pasted CV) carries contact details and ID
// numbers around a CV's prose, not just in the obvious fields.
func adversarialCVs() []domain.CV {
	return []domain.CV{
		{
			ID:      uuid.New(),
			Contact: domain.Contact{Name: "A", Email: "a@example.com", Phone: "+27821234567", Address: "1 Road"},
			Summary: "Reach me at ashley@example.com or 082 123 4567 if you have questions.",
			Experience: []domain.ExperienceEntry{
				{
					Employer: "Acme",
					Title:    "Engineer",
					Bullets:  []string{"Managed vendor relationships; contact was vendor@example.com.", "ID 8501015800082 used for site access badge."},
				},
			},
			References: []domain.Reference{{Name: "Jane", Contact: "jane@example.com"}},
		},
		{
			ID:      uuid.New(),
			Summary: "ID Number 9202204800083 for background check purposes.",
		},
	}
}

func TestStripForLLM_Fuzz_NoPIISurvivesInOutput(t *testing.T) {
	for i, cv := range adversarialCVs() {
		stripped := domain.StripForLLM(cv)
		payload, err := json.Marshal(stripped)
		if err != nil {
			t.Fatalf("fixture %d: marshal: %v", i, err)
		}
		s := string(payload)

		if emailPattern.MatchString(s) {
			t.Errorf("fixture %d: stripped CV still contains an email: %s", i, s)
		}
		if phonePattern.MatchString(s) {
			t.Errorf("fixture %d: stripped CV still contains a phone number: %s", i, s)
		}
		if saIDPattern.MatchString(s) {
			t.Errorf("fixture %d: stripped CV still contains a 13-digit ID-shaped number: %s", i, s)
		}
	}
}
