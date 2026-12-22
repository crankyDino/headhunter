package searchprofile_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/searchprofile"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

// fakeRepository is a minimal in-memory domain.SearchProfileRepository —
// these tests cover the handlers' own logic (pass-through, error
// propagation), not cross-user isolation, which is already proven for
// real in internal/infrastructure/db/searchprofilerepository_test.go.
type fakeRepository struct {
	createFn func(ctx context.Context, userID uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error)
	getFn    func(ctx context.Context, userID, id uuid.UUID) (domain.SearchProfile, error)
	listFn   func(ctx context.Context, userID uuid.UUID) ([]domain.SearchProfile, error)
	updateFn func(ctx context.Context, userID, id uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error)
	deleteFn func(ctx context.Context, userID, id uuid.UUID) error
}

func (f *fakeRepository) Create(ctx context.Context, userID uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
	return f.createFn(ctx, userID, p)
}
func (f *fakeRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.SearchProfile, error) {
	return f.getFn(ctx, userID, id)
}
func (f *fakeRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.SearchProfile, error) {
	return f.listFn(ctx, userID)
}
func (f *fakeRepository) Update(ctx context.Context, userID, id uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
	return f.updateFn(ctx, userID, id, p)
}
func (f *fakeRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return f.deleteFn(ctx, userID, id)
}
func (f *fakeRepository) ListAll(context.Context) ([]domain.OwnedSearchProfile, error) {
	panic("not used by these tests")
}

func TestCreateHandler_PassesThroughAndPropagatesID(t *testing.T) {
	wantUserID := uuid.New()
	repo := &fakeRepository{
		createFn: func(_ context.Context, userID uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
			if userID != wantUserID {
				t.Fatalf("got userID %v, want %v", userID, wantUserID)
			}
			p.ID = uuid.New()
			return p, nil
		},
	}
	h := searchprofile.CreateHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), searchprofile.CreateCommand{
		UserID:  wantUserID,
		Profile: domain.SearchProfile{Name: "My feed"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Profile.ID == uuid.Nil || resp.Profile.Name != "My feed" {
		t.Fatalf("got %+v, want created profile with ID populated", resp.Profile)
	}
}

func TestListHandler_PassesThroughResult(t *testing.T) {
	repo := &fakeRepository{
		listFn: func(context.Context, uuid.UUID) ([]domain.SearchProfile, error) {
			return []domain.SearchProfile{{Name: "One"}, {Name: "Two"}}, nil
		},
	}
	h := searchprofile.ListHandler{Repo: repo}

	resp, err := h.Handle(context.Background(), searchprofile.ListQuery{UserID: uuid.New()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Profiles) != 2 {
		t.Fatalf("got %d profiles, want 2", len(resp.Profiles))
	}
}

func TestGetHandler_PropagatesNotFound(t *testing.T) {
	repo := &fakeRepository{
		getFn: func(context.Context, uuid.UUID, uuid.UUID) (domain.SearchProfile, error) {
			return domain.SearchProfile{}, domain.ErrSearchProfileNotFound
		},
	}
	h := searchprofile.GetHandler{Repo: repo}

	_, err := h.Handle(context.Background(), searchprofile.GetQuery{UserID: uuid.New(), ID: uuid.New()})
	if !errors.Is(err, domain.ErrSearchProfileNotFound) {
		t.Fatalf("got %v, want domain.ErrSearchProfileNotFound", err)
	}
}

func TestUpdateHandler_PassesThroughResult(t *testing.T) {
	repo := &fakeRepository{
		updateFn: func(_ context.Context, _, id uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
			p.ID = id
			return p, nil
		},
	}
	h := searchprofile.UpdateHandler{Repo: repo}
	id := uuid.New()

	resp, err := h.Handle(context.Background(), searchprofile.UpdateCommand{
		UserID:  uuid.New(),
		ID:      id,
		Profile: domain.SearchProfile{Name: "Renamed"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Profile.ID != id || resp.Profile.Name != "Renamed" {
		t.Fatalf("got %+v, want ID %v and name Renamed", resp.Profile, id)
	}
}

func TestDeleteHandler_PropagatesNotFound(t *testing.T) {
	repo := &fakeRepository{
		deleteFn: func(context.Context, uuid.UUID, uuid.UUID) error {
			return domain.ErrSearchProfileNotFound
		},
	}
	h := searchprofile.DeleteHandler{Repo: repo}

	_, err := h.Handle(context.Background(), searchprofile.DeleteCommand{UserID: uuid.New(), ID: uuid.New()})
	if !errors.Is(err, domain.ErrSearchProfileNotFound) {
		t.Fatalf("got %v, want domain.ErrSearchProfileNotFound", err)
	}
}
