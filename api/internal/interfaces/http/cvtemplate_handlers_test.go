package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appcvt "github.com/crankyDino/headhunter/api/internal/application/cvtemplate"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeCVTemplateStorage struct {
	uploaded map[string][]byte
	deleted  map[string]bool
}

func newFakeCVTemplateStorage() *fakeCVTemplateStorage {
	return &fakeCVTemplateStorage{uploaded: map[string][]byte{}, deleted: map[string]bool{}}
}

func (f *fakeCVTemplateStorage) Upload(_ context.Context, path, _ string, body []byte) error {
	f.uploaded[path] = body
	return nil
}

func (f *fakeCVTemplateStorage) Delete(_ context.Context, path string) error {
	f.deleted[path] = true
	return nil
}

type fakeCVTemplateRepo struct {
	byID map[uuid.UUID]domain.CVTemplate
}

func newFakeCVTemplateRepo() *fakeCVTemplateRepo {
	return &fakeCVTemplateRepo{byID: map[uuid.UUID]domain.CVTemplate{}}
}

func (f *fakeCVTemplateRepo) Create(_ context.Context, userID uuid.UUID, t domain.CVTemplate) (domain.CVTemplate, error) {
	t.ID = uuid.New()
	t.UserID = userID
	f.byID[t.ID] = t
	return t, nil
}

func (f *fakeCVTemplateRepo) List(_ context.Context, userID uuid.UUID) ([]domain.CVTemplate, error) {
	var out []domain.CVTemplate
	for _, t := range f.byID {
		if t.UserID == userID {
			out = append(out, t)
		}
	}
	return out, nil
}

func (f *fakeCVTemplateRepo) Get(_ context.Context, userID, id uuid.UUID) (domain.CVTemplate, error) {
	t, ok := f.byID[id]
	if !ok || t.UserID != userID {
		return domain.CVTemplate{}, domain.ErrCVTemplateNotFound
	}
	return t, nil
}

func (f *fakeCVTemplateRepo) Delete(_ context.Context, userID, id uuid.UUID) error {
	t, ok := f.byID[id]
	if !ok || t.UserID != userID {
		return domain.ErrCVTemplateNotFound
	}
	delete(f.byID, id)
	return nil
}

func newCVTemplateTestRouter(storage *fakeCVTemplateStorage, repo *fakeCVTemplateRepo, verifier fakeVerifier) http.Handler {
	m := mediator.New()
	mediator.Register[appcvt.UploadCommand, appcvt.TemplateResponse](m, appcvt.UploadHandler{Storage: storage, Repo: repo})
	mediator.Register[appcvt.ListQuery, appcvt.ListResponse](m, appcvt.ListHandler{Repo: repo})
	mediator.Register[appcvt.DeleteCommand, appcvt.DeleteResponse](m, appcvt.DeleteHandler{Repo: repo, Storage: storage})
	return httpapi.NewRouter(m, verifier)
}

func multipartTemplateUpload(t *testing.T, name, templateType, filename, content string) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	_ = w.WriteField("name", name)
	_ = w.WriteField("template_type", templateType)
	part, err := w.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	_, _ = part.Write([]byte(content))
	_ = w.Close()
	return body, w.FormDataContentType()
}

func TestUploadCVTemplate_FullFlow(t *testing.T) {
	userID := uuid.New()
	storage := newFakeCVTemplateStorage()
	repo := newFakeCVTemplateRepo()
	router := newCVTemplateTestRouter(storage, repo, fakeVerifier{userID: userID})

	body, contentType := multipartTemplateUpload(t, "Master template", "handlebars", "template.hbs", "{{name}}")
	req := httptest.NewRequest(http.MethodPost, "/cv-templates", body)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var created struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if created.Name != "Master template" || created.Type != "handlebars" {
		t.Fatalf("got %+v", created)
	}
	if len(storage.uploaded) != 1 {
		t.Fatalf("got %d uploaded objects, want 1", len(storage.uploaded))
	}
}

func TestListCVTemplates_ReturnsOnlyTheCallersOwn(t *testing.T) {
	userA, userB := uuid.New(), uuid.New()
	repo := newFakeCVTemplateRepo()
	if _, err := repo.Create(context.Background(), userA, domain.CVTemplate{Name: "A's"}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := repo.Create(context.Background(), userB, domain.CVTemplate{Name: "B's"}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	router := newCVTemplateTestRouter(newFakeCVTemplateStorage(), repo, fakeVerifier{userID: userA})

	req := httptest.NewRequest(http.MethodGet, "/cv-templates", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Templates []struct {
			Name string `json:"name"`
		} `json:"templates"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Templates) != 1 || body.Templates[0].Name != "A's" {
		t.Fatalf("got %+v, want exactly A's own template", body.Templates)
	}
}

func TestDeleteCVTemplate_AnotherUsers_Returns404(t *testing.T) {
	owner, intruder := uuid.New(), uuid.New()
	repo := newFakeCVTemplateRepo()
	storage := newFakeCVTemplateStorage()
	created, err := repo.Create(context.Background(), owner, domain.CVTemplate{Name: "Owner's", StoragePath: "p"})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	router := newCVTemplateTestRouter(storage, repo, fakeVerifier{userID: intruder})

	req := httptest.NewRequest(http.MethodDelete, "/cv-templates/"+created.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestUploadCVTemplate_NoAuth_Returns401(t *testing.T) {
	router := newCVTemplateTestRouter(newFakeCVTemplateStorage(), newFakeCVTemplateRepo(), fakeVerifier{})

	body, contentType := multipartTemplateUpload(t, "x", "plain_text", "x.txt", "x")
	req := httptest.NewRequest(http.MethodPost, "/cv-templates", body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
