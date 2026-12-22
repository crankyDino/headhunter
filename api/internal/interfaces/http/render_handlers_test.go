package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/google/uuid"

	apprender "github.com/crankyDino/headhunter/api/internal/application/render"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeRenderTemplateRepo struct {
	byID map[uuid.UUID]domain.CVTemplate
}

func (f fakeRenderTemplateRepo) Get(_ context.Context, _ uuid.UUID, id uuid.UUID) (domain.CVTemplate, error) {
	t, ok := f.byID[id]
	if !ok {
		return domain.CVTemplate{}, domain.ErrCVTemplateNotFound
	}
	return t, nil
}

type fakeRenderCVRepo struct {
	byID map[uuid.UUID]domain.CV
}

func (f fakeRenderCVRepo) Get(_ context.Context, _ uuid.UUID, id uuid.UUID) (domain.CV, error) {
	cv, ok := f.byID[id]
	if !ok {
		return domain.CV{}, domain.ErrCVNotFound
	}
	return cv, nil
}

type fakeRenderStorage struct{}

func (fakeRenderStorage) Download(context.Context, string) ([]byte, error) {
	return []byte("{{name}}"), nil
}

type fakeDocumentRenderer struct{}

func (fakeDocumentRenderer) Render(_ context.Context, _ domain.RenderInput, outPath string) error {
	return os.WriteFile(outPath, []byte("Ashley Example"), 0o600)
}

func TestRenderCV_FullFlow_StreamsRenderedFile(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()
	cvID := uuid.New()

	m := mediator.New()
	mediator.Register[apprender.RenderCVQuery, apprender.RenderCVResponse](m, apprender.RenderCVHandler{
		Templates: fakeRenderTemplateRepo{byID: map[uuid.UUID]domain.CVTemplate{templateID: {ID: templateID, Type: domain.TemplateTypePlainText}}},
		CVs:       fakeRenderCVRepo{byID: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Storage:   fakeRenderStorage{},
		Renderer:  fakeDocumentRenderer{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodGet, "/cv-templates/"+templateID.String()+"/render?cv_id="+cvID.String(), nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if rec.Body.String() != "Ashley Example" {
		t.Fatalf("got body %q, want the rendered file's contents streamed back", rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/plain" {
		t.Fatalf("got Content-Type %q, want text/plain for a plain_text template", ct)
	}
}

func TestRenderCV_MissingCVIDParam_Returns400(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()
	m := mediator.New()
	mediator.Register[apprender.RenderCVQuery, apprender.RenderCVResponse](m, apprender.RenderCVHandler{
		Templates: fakeRenderTemplateRepo{byID: map[uuid.UUID]domain.CVTemplate{templateID: {ID: templateID}}},
		CVs:       fakeRenderCVRepo{},
		Storage:   fakeRenderStorage{},
		Renderer:  fakeDocumentRenderer{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodGet, "/cv-templates/"+templateID.String()+"/render", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestRenderCV_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[apprender.RenderCVQuery, apprender.RenderCVResponse](m, apprender.RenderCVHandler{
		Templates: fakeRenderTemplateRepo{}, CVs: fakeRenderCVRepo{}, Storage: fakeRenderStorage{}, Renderer: fakeDocumentRenderer{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodGet, "/cv-templates/"+uuid.New().String()+"/render?cv_id="+uuid.New().String(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
