package cvtemplate_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/cvtemplate"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeTemplateStorage struct {
	uploaded map[string][]byte
	deleted  map[string]bool
}

func newFakeTemplateStorage() *fakeTemplateStorage {
	return &fakeTemplateStorage{uploaded: map[string][]byte{}, deleted: map[string]bool{}}
}

func (f *fakeTemplateStorage) Upload(_ context.Context, path, _ string, body []byte) error {
	f.uploaded[path] = body
	return nil
}

func (f *fakeTemplateStorage) Delete(_ context.Context, path string) error {
	f.deleted[path] = true
	delete(f.uploaded, path)
	return nil
}

type fakeCVTemplateRepository struct {
	created []domain.CVTemplate
	byID    map[uuid.UUID]domain.CVTemplate
}

func newFakeCVTemplateRepository() *fakeCVTemplateRepository {
	return &fakeCVTemplateRepository{byID: map[uuid.UUID]domain.CVTemplate{}}
}

func (f *fakeCVTemplateRepository) Create(_ context.Context, userID uuid.UUID, t domain.CVTemplate) (domain.CVTemplate, error) {
	t.ID = uuid.New()
	t.UserID = userID
	f.created = append(f.created, t)
	f.byID[t.ID] = t
	return t, nil
}

func (f *fakeCVTemplateRepository) List(_ context.Context, userID uuid.UUID) ([]domain.CVTemplate, error) {
	var out []domain.CVTemplate
	for _, t := range f.byID {
		if t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeCVTemplateRepository) Get(_ context.Context, userID, id uuid.UUID) (domain.CVTemplate, error) {
	t, ok := f.byID[id]
	if !ok || t.UserID != userID {
		return domain.CVTemplate{}, domain.ErrCVTemplateNotFound
	}
	return t, nil
}

func (f *fakeCVTemplateRepository) Delete(_ context.Context, userID, id uuid.UUID) error {
	t, ok := f.byID[id]
	if !ok || t.UserID != userID {
		return domain.ErrCVTemplateNotFound
	}
	delete(f.byID, id)
	return nil
}

func TestUploadCVTemplateHandler_UploadsBytesAndRecordsMetadata(t *testing.T) {
	storageFake := newFakeTemplateStorage()
	repoFake := newFakeCVTemplateRepository()
	h := cvtemplate.UploadHandler{Storage: storageFake, Repo: repoFake}
	userID := uuid.New()

	resp, err := h.Handle(context.Background(), cvtemplate.UploadCommand{
		UserID:      userID,
		Name:        "My template",
		Type:        domain.TemplateTypeHandlebars,
		ContentType: "text/plain",
		Body:        []byte("hello"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Template.Name != "My template" || resp.Template.Type != domain.TemplateTypeHandlebars {
		t.Fatalf("got %+v", resp.Template)
	}
	uploaded, ok := storageFake.uploaded[resp.Template.StoragePath]
	if !ok || string(uploaded) != "hello" {
		t.Fatalf("expected the bytes to reach storage at %q, got %v", resp.Template.StoragePath, storageFake.uploaded)
	}
}

func TestDeleteCVTemplateHandler_DeletesFromStorageAndMetadata(t *testing.T) {
	storageFake := newFakeTemplateStorage()
	repoFake := newFakeCVTemplateRepository()
	uploadHandler := cvtemplate.UploadHandler{Storage: storageFake, Repo: repoFake}
	userID := uuid.New()

	uploaded, err := uploadHandler.Handle(context.Background(), cvtemplate.UploadCommand{
		UserID: userID, Name: "t", Type: domain.TemplateTypePlainText, ContentType: "text/plain", Body: []byte("x"),
	})
	if err != nil {
		t.Fatalf("seed upload: %v", err)
	}

	deleteHandler := cvtemplate.DeleteHandler{Storage: storageFake, Repo: repoFake}
	_, err = deleteHandler.Handle(context.Background(), cvtemplate.DeleteCommand{UserID: userID, ID: uploaded.Template.ID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !storageFake.deleted[uploaded.Template.StoragePath] {
		t.Fatal("expected the storage object to be deleted")
	}
	if _, err := repoFake.Get(context.Background(), userID, uploaded.Template.ID); err != domain.ErrCVTemplateNotFound {
		t.Fatalf("got %v, want ErrCVTemplateNotFound after delete", err)
	}
}

func TestDeleteCVTemplateHandler_AnotherUsersTemplate_PropagatesNotFound(t *testing.T) {
	storageFake := newFakeTemplateStorage()
	repoFake := newFakeCVTemplateRepository()
	uploadHandler := cvtemplate.UploadHandler{Storage: storageFake, Repo: repoFake}
	owner := uuid.New()
	intruder := uuid.New()

	uploaded, err := uploadHandler.Handle(context.Background(), cvtemplate.UploadCommand{
		UserID: owner, Name: "t", Type: domain.TemplateTypePlainText, ContentType: "text/plain", Body: []byte("x"),
	})
	if err != nil {
		t.Fatalf("seed upload: %v", err)
	}

	deleteHandler := cvtemplate.DeleteHandler{Storage: storageFake, Repo: repoFake}
	_, err = deleteHandler.Handle(context.Background(), cvtemplate.DeleteCommand{UserID: intruder, ID: uploaded.Template.ID})
	if err != domain.ErrCVTemplateNotFound {
		t.Fatalf("got %v, want ErrCVTemplateNotFound", err)
	}
	// The storage object must survive — an intruder's failed delete is
	// never allowed to delete the real owner's file.
	if storageFake.deleted[uploaded.Template.StoragePath] {
		t.Fatal("storage object was deleted despite the metadata delete being rejected")
	}
}
