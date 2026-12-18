package domain_test

import (
	"strings"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

func TestDetectSpecialInfo_FindsSAIDNumber(t *testing.T) {
	warnings := domain.DetectSpecialInfo("ID Number: 8501015800082")
	assertHasWarningContaining(t, warnings, "ID number")
}

func TestDetectSpecialInfo_FindsRaceOrEEKeywords(t *testing.T) {
	warnings := domain.DetectSpecialInfo("EE status: African, Female")
	assertHasWarningContaining(t, warnings, "race/EE")
}

func TestDetectSpecialInfo_FindsHealthKeywords(t *testing.T) {
	warnings := domain.DetectSpecialInfo("Disclosed disability: uses a wheelchair")
	assertHasWarningContaining(t, warnings, "health")
}

func TestDetectSpecialInfo_FindsReligionKeywords(t *testing.T) {
	warnings := domain.DetectSpecialInfo("Religion: Christian, attends church weekly")
	assertHasWarningContaining(t, warnings, "religion")
}

func TestDetectSpecialInfo_FindsCriminalRecordKeywords(t *testing.T) {
	warnings := domain.DetectSpecialInfo("Criminal record: none. Previous conviction cleared in 2019.")
	assertHasWarningContaining(t, warnings, "criminal record")
}

func TestDetectSpecialInfo_CleanTextHasNoWarnings(t *testing.T) {
	warnings := domain.DetectSpecialInfo("Senior Engineer at Acme Corp, built scalable systems with Go.")
	if len(warnings) != 0 {
		t.Fatalf("expected no warnings for clean text, got %v", warnings)
	}
}

func assertHasWarningContaining(t *testing.T, warnings []string, substr string) {
	t.Helper()
	for _, w := range warnings {
		if strings.Contains(strings.ToLower(w), strings.ToLower(substr)) {
			return
		}
	}
	t.Fatalf("expected a warning containing %q, got %v", substr, warnings)
}
