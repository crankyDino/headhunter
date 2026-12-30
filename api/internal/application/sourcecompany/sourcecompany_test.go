package sourcecompany_test

import (
	"context"
	"errors"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/application/sourcecompany"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeCompanyLister struct {
	companies []domain.SourceCompany
	err       error
}

func (f fakeCompanyLister) List(context.Context) ([]domain.SourceCompany, error) {
	return f.companies, f.err
}

func TestListHandler_ReturnsEverything_EnabledAndDisabled(t *testing.T) {
	companies := []domain.SourceCompany{
		{Platform: "greenhouse", CompanySlug: "acme", Enabled: true},
		{Platform: "lever", CompanySlug: "paused-co", Enabled: false},
	}
	h := sourcecompany.ListHandler{Companies: fakeCompanyLister{companies: companies}}

	resp, err := h.Handle(context.Background(), sourcecompany.ListQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Companies) != 2 {
		t.Fatalf("got %d companies, want 2", len(resp.Companies))
	}
}

func TestListHandler_PropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("db down")
	h := sourcecompany.ListHandler{Companies: fakeCompanyLister{err: wantErr}}

	_, err := h.Handle(context.Background(), sourcecompany.ListQuery{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
}
