package account_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/account"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeCVLister struct {
	cvs []domain.CV
}

func (f fakeCVLister) List(context.Context, uuid.UUID) ([]domain.CV, error) {
	return f.cvs, nil
}

type fakeProfileLister struct {
	profiles []domain.SearchProfile
}

func (f fakeProfileLister) List(context.Context, uuid.UUID) ([]domain.SearchProfile, error) {
	return f.profiles, nil
}

func TestExportDataHandler_AggregatesCVsAndSearchProfiles(t *testing.T) {
	userID := uuid.New()
	h := account.ExportDataHandler{
		CVs:            fakeCVLister{cvs: []domain.CV{{Label: "Master"}}},
		SearchProfiles: fakeProfileLister{profiles: []domain.SearchProfile{{Name: "Backend roles"}}},
	}

	resp, err := h.Handle(context.Background(), account.ExportDataQuery{UserID: userID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.CVs) != 1 || resp.CVs[0].Label != "Master" {
		t.Fatalf("got CVs %+v", resp.CVs)
	}
	if len(resp.SearchProfiles) != 1 || resp.SearchProfiles[0].Name != "Backend roles" {
		t.Fatalf("got SearchProfiles %+v", resp.SearchProfiles)
	}
}

type failingCVLister struct{}

func (failingCVLister) List(context.Context, uuid.UUID) ([]domain.CV, error) {
	return nil, errors.New("boom")
}

func TestExportDataHandler_PropagatesCVRepositoryError(t *testing.T) {
	h := account.ExportDataHandler{
		CVs:            failingCVLister{},
		SearchProfiles: fakeProfileLister{},
	}

	_, err := h.Handle(context.Background(), account.ExportDataQuery{UserID: uuid.New()})
	if err == nil {
		t.Fatal("expected the CV repository's error to propagate")
	}
}
