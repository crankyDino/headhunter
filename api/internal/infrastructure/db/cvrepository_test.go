package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func sampleCV(label string, isMaster bool) domain.CV {
	return domain.CV{
		Label:    label,
		IsMaster: isMaster,
		Contact:  domain.Contact{Name: "Test User"},
		Summary:  "A summary.",
		Skills:   []string{"Go"},
	}
}

func TestCVRepository_CreateThenGet_RoundTrips(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, sampleCV("Master", true))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("expected Create to populate an ID")
	}

	got, err := repo.Get(ctx, userID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Label != "Master" || !got.IsMaster || got.Summary != "A summary." {
		t.Fatalf("got %+v, want the created CV's data round-tripped", got)
	}
}

func TestCVRepository_Get_WrongUser_ReturnsErrCVNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleCV("A's CV", false))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = repo.Get(ctx, userB, created.ID)
	if !errors.Is(err, domain.ErrCVNotFound) {
		t.Fatalf("got %v, want domain.ErrCVNotFound (user B must not see user A's CV)", err)
	}
}

func TestCVRepository_List_OnlyReturnsCallersOwnCVs(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	if _, err := repo.Create(ctx, userA, sampleCV("A1", false)); err != nil {
		t.Fatalf("Create A1: %v", err)
	}
	if _, err := repo.Create(ctx, userB, sampleCV("B1", false)); err != nil {
		t.Fatalf("Create B1: %v", err)
	}

	list, err := repo.List(ctx, userA)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Label != "A1" {
		t.Fatalf("got %+v, want exactly user A's one CV", list)
	}
}

func TestCVRepository_Create_SecondMaster_ReturnsErrMultipleMasterCVs(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	if _, err := repo.Create(ctx, userID, sampleCV("Master 1", true)); err != nil {
		t.Fatalf("Create first master: %v", err)
	}

	_, err := repo.Create(ctx, userID, sampleCV("Master 2", true))
	if !errors.Is(err, domain.ErrMultipleMasterCVs) {
		t.Fatalf("got %v, want domain.ErrMultipleMasterCVs", err)
	}
}

func TestCVRepository_Create_SixthCV_ReturnsErrCVLimitReached(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	if _, err := repo.Create(ctx, userID, sampleCV("Master", true)); err != nil {
		t.Fatalf("Create master: %v", err)
	}
	for i := 0; i < 4; i++ {
		if _, err := repo.Create(ctx, userID, sampleCV("Supplementary", false)); err != nil {
			t.Fatalf("Create supplementary %d: %v", i, err)
		}
	}

	_, err := repo.Create(ctx, userID, sampleCV("One too many", false))
	if !errors.Is(err, domain.ErrCVLimitReached) {
		t.Fatalf("got %v, want domain.ErrCVLimitReached", err)
	}
}

func TestCVRepository_UpdateLabel_WrongUser_ReturnsErrCVNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleCV("Original", false))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = repo.UpdateLabel(ctx, userB, created.ID, "Hijacked")
	if !errors.Is(err, domain.ErrCVNotFound) {
		t.Fatalf("got %v, want domain.ErrCVNotFound", err)
	}
}

func TestCVRepository_UpdateContent_RoundTripsFullCVData(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, sampleCV("Original", false))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated := domain.CV{
		Summary: "An updated, much fuller summary.",
		Experience: []domain.ExperienceEntry{
			{Employer: "Acme Corp", Title: "Senior Engineer", StartDate: "2020", EndDate: "2024", Bullets: []string{"Did real work"}},
		},
		Education: []domain.EducationEntry{{Institution: "State U", Degree: "BSc", Field: "CS"}},
		Skills:    []string{"Go", "Postgres"},
		Contact:   domain.Contact{Name: "Real Name", Email: "real@example.invalid"},
	}
	result, err := repo.UpdateContent(ctx, userID, created.ID, updated)
	if err != nil {
		t.Fatalf("UpdateContent: %v", err)
	}
	if result.Summary != updated.Summary {
		t.Fatalf("got Summary %q, want %q", result.Summary, updated.Summary)
	}
	if len(result.Experience) != 1 || result.Experience[0].Employer != "Acme Corp" {
		t.Fatalf("got Experience %+v", result.Experience)
	}
	// Label/IsMaster are a separate concern (UpdateLabel) — UpdateContent
	// must leave them untouched.
	if result.Label != "Original" {
		t.Fatalf("got Label %q, want it preserved as %q", result.Label, "Original")
	}

	got, err := repo.Get(ctx, userID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Summary != updated.Summary || len(got.Skills) != 2 {
		t.Fatalf("got %+v, want the update to have persisted", got)
	}
}

func TestCVRepository_UpdateContent_WrongUser_ReturnsErrCVNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleCV("Original", false))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = repo.UpdateContent(ctx, userB, created.ID, domain.CV{Summary: "Hijacked"})
	if !errors.Is(err, domain.ErrCVNotFound) {
		t.Fatalf("got %v, want domain.ErrCVNotFound", err)
	}
}

func TestCVRepository_Delete_WrongUser_ReturnsErrCVNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleCV("A's CV", false))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	err = repo.Delete(ctx, userB, created.ID)
	if !errors.Is(err, domain.ErrCVNotFound) {
		t.Fatalf("got %v, want domain.ErrCVNotFound", err)
	}

	// Confirm it genuinely survived — the wrong-user delete must be a no-op,
	// not something that quietly succeeded against the wrong row.
	still, err := repo.Get(ctx, userA, created.ID)
	if err != nil {
		t.Fatalf("Get after failed delete attempt: %v", err)
	}
	if still.Label != "A's CV" {
		t.Fatalf("CV was altered by another user's failed delete: %+v", still)
	}
}
