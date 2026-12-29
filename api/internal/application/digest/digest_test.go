package digest_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/digest"
)

type fakeUserLister struct {
	ids []uuid.UUID
	err error
}

func (f fakeUserLister) ListEligibleUserIDs(_ context.Context) ([]uuid.UUID, error) {
	return f.ids, f.err
}

func TestListEligibleUsersHandler_ReturnsOneZeroedSummaryPerUser(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	h := digest.ListEligibleUsersHandler{Digest: fakeUserLister{ids: []uuid.UUID{a, b}}}

	resp, err := h.Handle(context.Background(), digest.ListEligibleUsersQuery{})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if len(resp.Summaries) != 2 {
		t.Fatalf("got %d summaries, want 2", len(resp.Summaries))
	}
	want := map[uuid.UUID]bool{a: true, b: true}
	for _, s := range resp.Summaries {
		if !want[s.UserID] {
			t.Errorf("unexpected user ID in summaries: %s", s.UserID)
		}
		// Scaffold: counts are always zero until real aggregation lands.
		if s.Relevant != 0 || s.AboveThreshold != 0 || s.ClosingSoon != 0 {
			t.Errorf("got non-zero counts %+v, want all zero (scaffold)", s)
		}
	}
}

func TestListEligibleUsersHandler_PropagatesRepositoryError(t *testing.T) {
	wantErr := errors.New("db down")
	h := digest.ListEligibleUsersHandler{Digest: fakeUserLister{err: wantErr}}

	_, err := h.Handle(context.Background(), digest.ListEligibleUsersQuery{})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got err %v, want %v", err, wantErr)
	}
}

func TestListEligibleUsersHandler_NoUsers_ReturnsEmptyNotNil(t *testing.T) {
	h := digest.ListEligibleUsersHandler{Digest: fakeUserLister{ids: nil}}

	resp, err := h.Handle(context.Background(), digest.ListEligibleUsersQuery{})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if resp.Summaries == nil {
		t.Fatal("got nil Summaries, want empty slice")
	}
	if len(resp.Summaries) != 0 {
		t.Fatalf("got %d summaries, want 0", len(resp.Summaries))
	}
}
