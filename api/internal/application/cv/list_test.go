package cv_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeListRepository struct {
	fakeCVRepository
	listFn func(ctx context.Context, userID uuid.UUID) ([]domain.CV, error)
}

func (f *fakeListRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.CV, error) {
	return f.listFn(ctx, userID)
}

func TestListHandler_PassesUserIDAndReturnsRepositoryResult(t *testing.T) {
	wantUserID := uuid.New()
	var gotUserID uuid.UUID
	repo := &fakeListRepository{
		listFn: func(_ context.Context, userID uuid.UUID) ([]domain.CV, error) {
			gotUserID = userID
			return []domain.CV{{Label: "One"}, {Label: "Two"}}, nil
		},
	}
	h := cv.ListHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), cv.ListQuery{UserID: wantUserID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUserID != wantUserID {
		t.Fatalf("repo got userID %v, want %v", gotUserID, wantUserID)
	}
	if len(resp.CVs) != 2 {
		t.Fatalf("got %d CVs, want 2", len(resp.CVs))
	}
}
