package ingestion_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/ingestion"
)

func TestNewSource_KnownPlatforms_ReturnsCorrectType(t *testing.T) {
	client := &http.Client{}
	cases := map[string]any{
		"greenhouse":       &ingestion.GreenhouseSource{},
		"lever":            &ingestion.LeverSource{},
		"ashby":            &ingestion.AshbySource{},
		"workable":         &ingestion.WorkableSource{},
		"adp-myjobs":       &ingestion.ADPMyJobsSource{},
		"adp-workforcenow": &ingestion.ADPWorkforceNowSource{},
	}
	for platform, want := range cases {
		src, err := ingestion.NewSource(platform, client)
		if err != nil {
			t.Fatalf("NewSource(%q): %v", platform, err)
		}
		if got := reflect.TypeOf(src); got != reflect.TypeOf(want) {
			t.Fatalf("NewSource(%q) got type %v, want %v", platform, got, reflect.TypeOf(want))
		}
	}
}

func TestNewSource_UnknownPlatform_ReturnsError(t *testing.T) {
	_, err := ingestion.NewSource("some-unheard-of-ats", &http.Client{})
	if err == nil {
		t.Fatal("expected an error for an unknown platform")
	}
}

func TestNewSource_IsCaseInsensitive(t *testing.T) {
	src, err := ingestion.NewSource("GreenHouse", &http.Client{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := src.(*ingestion.GreenhouseSource); !ok {
		t.Fatalf("got %T, want *ingestion.GreenhouseSource", src)
	}
}
