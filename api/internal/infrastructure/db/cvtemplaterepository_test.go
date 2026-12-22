package db_test

import (
	"context"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db"
)

func TestCVTemplateRepository_CreateThenGet_RoundTrips(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVTemplateRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, domain.CVTemplate{
		Name:        "My handlebars template",
		Type:        domain.TemplateTypeHandlebars,
		StoragePath: userID.String() + "/template.hbs",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	fetched, err := repo.Get(ctx, userID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if fetched.Name != "My handlebars template" || fetched.Type != domain.TemplateTypeHandlebars {
		t.Fatalf("got %+v, want the round-tripped values", fetched)
	}
}

func TestCVTemplateRepository_CrossUserIsolation(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVTemplateRepository(pool)
	ctx := context.Background()
	owner := createTestUser(t, pool)
	intruder := createTestUser(t, pool)

	created, err := repo.Create(ctx, owner, domain.CVTemplate{
		Name: "Owner's template", Type: domain.TemplateTypePlainText, StoragePath: "p",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := repo.Get(ctx, intruder, created.ID); err != domain.ErrCVTemplateNotFound {
		t.Fatalf("got %v, want ErrCVTemplateNotFound for another user's template (no existence leak)", err)
	}
	if err := repo.Delete(ctx, intruder, created.ID); err != domain.ErrCVTemplateNotFound {
		t.Fatalf("got %v, want ErrCVTemplateNotFound for a cross-user delete attempt", err)
	}

	// The template must still exist for its real owner — the failed
	// cross-user delete must be a genuine no-op.
	if _, err := repo.Get(ctx, owner, created.ID); err != nil {
		t.Fatalf("owner's template should have survived the intruder's failed delete: %v", err)
	}

	list, err := repo.List(ctx, intruder)
	if err != nil {
		t.Fatalf("List for intruder: %v", err)
	}
	if len(list) != 0 {
		t.Fatalf("got %d templates for intruder, want 0 (owner's template must not leak into their list)", len(list))
	}
}

func TestCVTemplateRepository_Delete_RemovesIt(t *testing.T) {
	pool := requirePool(t)
	repo := db.NewCVTemplateRepository(pool)
	ctx := context.Background()
	userID := createTestUser(t, pool)

	created, err := repo.Create(ctx, userID, domain.CVTemplate{
		Name: "To delete", Type: domain.TemplateTypePlainText, StoragePath: "p",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := repo.Delete(ctx, userID, created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.Get(ctx, userID, created.ID); err != domain.ErrCVTemplateNotFound {
		t.Fatalf("got %v, want ErrCVTemplateNotFound after delete", err)
	}
}
