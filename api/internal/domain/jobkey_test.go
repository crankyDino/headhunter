package domain_test

import (
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

func TestJobKey_SameCompanyAndTitle_ProducesSameKey(t *testing.T) {
	a := domain.JobKey("Acme Corp", "Senior Go Engineer")
	b := domain.JobKey("Acme Corp", "Senior Go Engineer")

	if a != b {
		t.Fatalf("expected identical keys, got %q and %q", a, b)
	}
}

func TestJobKey_IsCaseAndWhitespaceInsensitive(t *testing.T) {
	a := domain.JobKey("Acme Corp", "Senior Go Engineer")
	b := domain.JobKey("  ACME   CORP  ", "senior   go engineer")

	if a != b {
		t.Fatalf("expected normalization to make these equal, got %q and %q", a, b)
	}
}

func TestJobKey_IsPunctuationInsensitive(t *testing.T) {
	a := domain.JobKey("Acme Corp", "Senior Go Engineer")
	b := domain.JobKey("Acme Corp.", "Senior Go Engineer!")

	if a != b {
		t.Fatalf("expected punctuation to be ignored, got %q and %q", a, b)
	}
}

func TestJobKey_DifferentTitle_ProducesDifferentKey(t *testing.T) {
	a := domain.JobKey("Acme Corp", "Senior Go Engineer")
	b := domain.JobKey("Acme Corp", "Junior Go Engineer")

	if a == b {
		t.Fatalf("expected different titles to produce different keys, both were %q", a)
	}
}

func TestJobKey_DifferentCompany_ProducesDifferentKey(t *testing.T) {
	a := domain.JobKey("Acme Corp", "Senior Go Engineer")
	b := domain.JobKey("Globex Corp", "Senior Go Engineer")

	if a == b {
		t.Fatalf("expected different companies to produce different keys, both were %q", a)
	}
}
