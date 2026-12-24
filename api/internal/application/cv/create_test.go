package cv_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

// fakeCVRepository is a minimal in-memory domain.CVRepository, used so
// application-layer handlers are testable without a database — real
// cross-user isolation is already proven at the repository level
// (internal/infrastructure/db/cvrepository_test.go); these tests cover the
// handler's own logic (mapping, validation ordering), not isolation again.
type fakeCVRepository struct {
	createFn func(ctx context.Context, userID uuid.UUID, c domain.CV) (domain.CV, error)
}

func (f *fakeCVRepository) Create(ctx context.Context, userID uuid.UUID, c domain.CV) (domain.CV, error) {
	return f.createFn(ctx, userID, c)
}
func (f *fakeCVRepository) Get(context.Context, uuid.UUID, uuid.UUID) (domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVRepository) List(context.Context, uuid.UUID) ([]domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVRepository) UpdateLabel(context.Context, uuid.UUID, uuid.UUID, string) (domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVRepository) UpdateContent(context.Context, uuid.UUID, uuid.UUID, domain.CV) (domain.CV, error) {
	panic("not used by this test")
}
func (f *fakeCVRepository) Delete(context.Context, uuid.UUID, uuid.UUID) error {
	panic("not used by this test")
}

func TestCreateHandler_PassesUserIDAndCVToRepository(t *testing.T) {
	wantUserID := uuid.New()
	var gotUserID uuid.UUID
	var gotLabel string
	repo := &fakeCVRepository{
		createFn: func(_ context.Context, userID uuid.UUID, c domain.CV) (domain.CV, error) {
			gotUserID = userID
			gotLabel = c.Label
			c.ID = uuid.New()
			return c, nil
		},
	}
	h := cv.CreateHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), cv.CreateCommand{
		UserID: wantUserID,
		CV:     domain.CV{Label: "My CV"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotUserID != wantUserID {
		t.Fatalf("repo got userID %v, want %v", gotUserID, wantUserID)
	}
	if gotLabel != "My CV" {
		t.Fatalf("repo got label %q, want %q", gotLabel, "My CV")
	}
	if resp.CV.ID == uuid.Nil {
		t.Fatal("expected the handler to return the created CV with its ID populated")
	}
}

func TestCreateHandler_PropagatesRepositoryError(t *testing.T) {
	repo := &fakeCVRepository{
		createFn: func(context.Context, uuid.UUID, domain.CV) (domain.CV, error) {
			return domain.CV{}, domain.ErrCVLimitReached
		},
	}
	h := cv.CreateHandler{Repo: repo}

	_, err := h.Handle(context.Background(), cv.CreateCommand{UserID: uuid.New(), CV: domain.CV{Label: "x"}})
	if !errors.Is(err, domain.ErrCVLimitReached) {
		t.Fatalf("got %v, want domain.ErrCVLimitReached", err)
	}
}
