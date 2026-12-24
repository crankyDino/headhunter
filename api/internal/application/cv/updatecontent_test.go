package cv_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeCVContentRepository struct {
	updateFn func(ctx context.Context, userID, id uuid.UUID, c domain.CV) (domain.CV, error)
}

func (f *fakeCVContentRepository) Create(context.Context, uuid.UUID, domain.CV) (domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVContentRepository) Get(context.Context, uuid.UUID, uuid.UUID) (domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVContentRepository) List(context.Context, uuid.UUID) ([]domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVContentRepository) UpdateLabel(context.Context, uuid.UUID, uuid.UUID, string) (domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVContentRepository) UpdateContent(ctx context.Context, userID, id uuid.UUID, c domain.CV) (domain.CV, error) {
	return f.updateFn(ctx, userID, id, c)
}
func (f *fakeCVContentRepository) Delete(context.Context, uuid.UUID, uuid.UUID) error {
	panic("not used by this test")
}

func TestUpdateContentHandler_PassesUserIDAndCVToRepository(t *testing.T) {
	wantUserID := uuid.New()
	wantID := uuid.New()
	var gotUserID, gotID uuid.UUID
	var gotCV domain.CV
	repo := &fakeCVContentRepository{
		updateFn: func(_ context.Context, userID, id uuid.UUID, c domain.CV) (domain.CV, error) {
			gotUserID, gotID, gotCV = userID, id, c
			c.ID = id
			return c, nil
		},
	}
	h := cv.UpdateContentHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), cv.UpdateContentCommand{
		UserID: wantUserID, ID: wantID, CV: domain.CV{Summary: "New summary"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUserID != wantUserID || gotID != wantID {
		t.Fatalf("repo got (%v, %v), want (%v, %v)", gotUserID, gotID, wantUserID, wantID)
	}
	if gotCV.Summary != "New summary" {
		t.Fatalf("repo got Summary %q", gotCV.Summary)
	}
	if resp.CV.ID != wantID {
		t.Fatalf("got response ID %v, want %v", resp.CV.ID, wantID)
	}
}

func TestUpdateContentHandler_PropagatesRepositoryError(t *testing.T) {
	repo := &fakeCVContentRepository{
		updateFn: func(context.Context, uuid.UUID, uuid.UUID, domain.CV) (domain.CV, error) {
			return domain.CV{}, domain.ErrCVNotFound
		},
	}
	h := cv.UpdateContentHandler{Repo: repo}

	_, err := h.Handle(context.Background(), cv.UpdateContentCommand{UserID: uuid.New(), ID: uuid.New()})
	if err != domain.ErrCVNotFound {
		t.Fatalf("got %v, want domain.ErrCVNotFound", err)
	}
}
