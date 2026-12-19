package cv_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeGetRepository struct {
	fakeCVRepository
	getFn func(ctx context.Context, userID, id uuid.UUID) (domain.CV, error)
}

func (f *fakeGetRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.CV, error) {
	return f.getFn(ctx, userID, id)
}

func TestGetHandler_PassesUserIDAndIDToRepository(t *testing.T) {
	wantUserID, wantID := uuid.New(), uuid.New()
	var gotUserID, gotID uuid.UUID
	repo := &fakeGetRepository{
		getFn: func(_ context.Context, userID, id uuid.UUID) (domain.CV, error) {
			gotUserID, gotID = userID, id
			return domain.CV{ID: id, Label: "Found"}, nil
		},
	}
	h := cv.GetHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), cv.GetQuery{UserID: wantUserID, ID: wantID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUserID != wantUserID || gotID != wantID {
		t.Fatalf("repo got (%v, %v), want (%v, %v)", gotUserID, gotID, wantUserID, wantID)
	}
	if resp.CV.Label != "Found" {
		t.Fatalf("got label %q, want %q", resp.CV.Label, "Found")
	}
}

func TestGetHandler_WrongUser_PropagatesErrCVNotFound(t *testing.T) {
	repo := &fakeGetRepository{
		getFn: func(context.Context, uuid.UUID, uuid.UUID) (domain.CV, error) {
			return domain.CV{}, domain.ErrCVNotFound
		},
	}
	h := cv.GetHandler{Repo: repo}

	_, err := h.Handle(context.Background(), cv.GetQuery{UserID: uuid.New(), ID: uuid.New()})
	if !errors.Is(err, domain.ErrCVNotFound) {
		t.Fatalf("got %v, want domain.ErrCVNotFound", err)
	}
}
