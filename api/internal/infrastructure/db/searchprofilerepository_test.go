package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func sampleSearchProfile(name string) domain.SearchProfile {
	minSalary := 50000
	return domain.SearchProfile{
		Name:        name,
		RoleSlugs:   []string{"backend-engineer"},
		Location:    "Cape Town",
		RemoteTypes: []domain.RemoteType{domain.RemoteTypeRemote, domain.RemoteTypeHybrid},
		MinSalary:   &minSalary,
		Keywords:    []string{"go", "postgres"},
		Exclusions:  []string{"php"},
	}
}

func TestSearchProfileRepository_Create_WithNilSlices_DoesNotError(t *testing.T) {
	// Regression: a domain.SearchProfile{} zero value has nil
	// RoleSlugs/Keywords/Exclusions, which must not violate the
	// not-null text[] columns (role_slugs, keywords, exclusions).
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, domain.SearchProfile{Name: "Bare minimum profile"})
	if err != nil {
		t.Fatalf("Create with nil slices: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("expected an ID")
	}
}

func TestSearchProfileRepository_CreateThenGet_RoundTrips(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, sampleSearchProfile("My feed"))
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
	if got.Name != "My feed" || got.Location != "Cape Town" || len(got.RoleSlugs) != 1 ||
		len(got.RemoteTypes) != 2 || got.MinSalary == nil || *got.MinSalary != 50000 ||
		len(got.Keywords) != 2 || len(got.Exclusions) != 1 {
		t.Fatalf("got %+v, want the created profile's data round-tripped", got)
	}
}

func TestSearchProfileRepository_Get_WrongUser_ReturnsErrSearchProfileNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleSearchProfile("A's feed"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = repo.Get(ctx, userB, created.ID)
	if !errors.Is(err, domain.ErrSearchProfileNotFound) {
		t.Fatalf("got %v, want domain.ErrSearchProfileNotFound", err)
	}
}

func TestSearchProfileRepository_List_OnlyReturnsCallersOwnProfiles(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	if _, err := repo.Create(ctx, userA, sampleSearchProfile("A1")); err != nil {
		t.Fatalf("Create A1: %v", err)
	}
	if _, err := repo.Create(ctx, userB, sampleSearchProfile("B1")); err != nil {
		t.Fatalf("Create B1: %v", err)
	}

	list, err := repo.List(ctx, userA)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Name != "A1" {
		t.Fatalf("got %+v, want exactly user A's one profile", list)
	}
}

func TestSearchProfileRepository_Update_WrongUser_ReturnsErrSearchProfileNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleSearchProfile("Original"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = repo.Update(ctx, userB, created.ID, sampleSearchProfile("Hijacked"))
	if !errors.Is(err, domain.ErrSearchProfileNotFound) {
		t.Fatalf("got %v, want domain.ErrSearchProfileNotFound", err)
	}
}

func TestSearchProfileRepository_Update_RoundTrips(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, sampleSearchProfile("Original"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated := sampleSearchProfile("Renamed")
	updated.Location = "Johannesburg"
	got, err := repo.Update(ctx, userID, created.ID, updated)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got.Name != "Renamed" || got.Location != "Johannesburg" {
		t.Fatalf("got %+v, want updated name and location", got)
	}
}

func TestSearchProfileRepository_Delete_WrongUser_ReturnsErrSearchProfileNotFound(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewSearchProfileRepository(pool)
	ctx := context.Background()
	userA := createTestUser(t, pool)
	userB := createTestUser(t, pool)

	created, err := repo.Create(ctx, userA, sampleSearchProfile("A's feed"))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	err = repo.Delete(ctx, userB, created.ID)
	if !errors.Is(err, domain.ErrSearchProfileNotFound) {
		t.Fatalf("got %v, want domain.ErrSearchProfileNotFound", err)
	}

	still, err := repo.Get(ctx, userA, created.ID)
	if err != nil {
		t.Fatalf("Get after failed delete attempt: %v", err)
	}
	if still.Name != "A's feed" {
		t.Fatalf("profile was altered by another user's failed delete: %+v", still)
	}
}
