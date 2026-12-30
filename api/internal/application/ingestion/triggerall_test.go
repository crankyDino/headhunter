package ingestion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/application/ingestion"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeCompanyLister struct {
	companies []domain.SourceCompany
	err       error
}

func (f fakeCompanyLister) ListEnabled(context.Context) ([]domain.SourceCompany, error) {
	return f.companies, f.err
}

// fakeSourceFactory maps platform name -> a pre-built domain.Source (or
// an error, for a platform that isn't a real adapter).
type fakeSourceFactory struct {
	sources map[string]domain.Source
}

func (f fakeSourceFactory) NewSource(platform string) (domain.Source, error) {
	src, ok := f.sources[platform]
	if !ok {
		return nil, errors.New("unknown platform: " + platform)
	}
	return src, nil
}

func TestTriggerAllHandler_IngestsEveryEnabledCompany(t *testing.T) {
	companies := fakeCompanyLister{companies: []domain.SourceCompany{
		{Platform: "greenhouse", CompanySlug: "acme"},
		{Platform: "lever", CompanySlug: "widgetco"},
	}}
	sources := fakeSourceFactory{sources: map[string]domain.Source{
		"greenhouse": fakeSource{listings: []domain.Listing{
			{Source: "greenhouse", ExternalID: "1", Title: "Backend Engineer", Company: "Acme Corp"},
		}},
		"lever": fakeSource{listings: []domain.Listing{
			{Source: "lever", ExternalID: "2", Title: "Frontend Engineer", Company: "WidgetCo"},
			{Source: "lever", ExternalID: "3", Title: "Designer", Company: "WidgetCo"},
		}},
	}}
	repo := &fakeListingRepository{}
	h := ingestion.TriggerAllHandler{Companies: companies, Sources: sources, Repo: repo}

	resp, err := h.Handle(context.Background(), ingestion.TriggerAllCommand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(resp.Results))
	}
	if len(repo.upserted) != 3 {
		t.Fatalf("got %d upserted listings across both companies, want 3", len(repo.upserted))
	}
	for _, r := range resp.Results {
		if r.Error != "" {
			t.Errorf("company %s/%s: unexpected error %q", r.Platform, r.CompanySlug, r.Error)
		}
	}
}

func TestTriggerAllHandler_OneCompanyFailing_DoesNotStopTheRest(t *testing.T) {
	companies := fakeCompanyLister{companies: []domain.SourceCompany{
		{Platform: "greenhouse", CompanySlug: "broken"},
		{Platform: "lever", CompanySlug: "fine"},
	}}
	sources := fakeSourceFactory{sources: map[string]domain.Source{
		"greenhouse": fakeSource{err: errors.New("rate limited")},
		"lever": fakeSource{listings: []domain.Listing{
			{Source: "lever", ExternalID: "4", Title: "Data Engineer", Company: "FineCo"},
		}},
	}}
	repo := &fakeListingRepository{}
	h := ingestion.TriggerAllHandler{Companies: companies, Sources: sources, Repo: repo}

	resp, err := h.Handle(context.Background(), ingestion.TriggerAllCommand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("got %d results, want 2", len(resp.Results))
	}

	var sawFailure, sawSuccess bool
	for _, r := range resp.Results {
		if r.CompanySlug == "broken" {
			sawFailure = r.Error != ""
		}
		if r.CompanySlug == "fine" {
			sawSuccess = r.Error == "" && r.Stored == 1
		}
	}
	if !sawFailure {
		t.Error("expected the 'broken' company's result to record an error")
	}
	if !sawSuccess {
		t.Error("expected the 'fine' company to still ingest successfully")
	}
}

func TestTriggerAllHandler_UnknownPlatform_RecordsErrorNotPanic(t *testing.T) {
	companies := fakeCompanyLister{companies: []domain.SourceCompany{
		{Platform: "myspace", CompanySlug: "acme"},
	}}
	sources := fakeSourceFactory{sources: map[string]domain.Source{}}
	repo := &fakeListingRepository{}
	h := ingestion.TriggerAllHandler{Companies: companies, Sources: sources, Repo: repo}

	resp, err := h.Handle(context.Background(), ingestion.TriggerAllCommand{})
	if err != nil {
		t.Fatalf("unexpected top-level error: %v", err)
	}
	if len(resp.Results) != 1 || resp.Results[0].Error == "" {
		t.Fatalf("got %+v, want one result with a non-empty Error", resp.Results)
	}
}

func TestTriggerAllHandler_NoEnabledCompanies_ReturnsEmptyNotNil(t *testing.T) {
	h := ingestion.TriggerAllHandler{Companies: fakeCompanyLister{}, Sources: fakeSourceFactory{}, Repo: &fakeListingRepository{}}

	resp, err := h.Handle(context.Background(), ingestion.TriggerAllCommand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Results == nil {
		t.Fatal("got nil Results, want empty slice")
	}
}

func TestTriggerAllHandler_PropagatesCompanyListError(t *testing.T) {
	wantErr := errors.New("db down")
	h := ingestion.TriggerAllHandler{Companies: fakeCompanyLister{err: wantErr}, Sources: fakeSourceFactory{}, Repo: &fakeListingRepository{}}

	_, err := h.Handle(context.Background(), ingestion.TriggerAllCommand{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
}
