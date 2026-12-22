package render_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	apprender "github.com/crankyDino/headhunter/api/internal/application/render"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeTemplateGetter struct {
	byID map[uuid.UUID]domain.CVTemplate
}

func (f fakeTemplateGetter) Get(_ context.Context, _ uuid.UUID, id uuid.UUID) (domain.CVTemplate, error) {
	t, ok := f.byID[id]
	if !ok {
		return domain.CVTemplate{}, domain.ErrCVTemplateNotFound
	}
	return t, nil
}

type fakeCVGetter struct {
	byID map[uuid.UUID]domain.CV
}

func (f fakeCVGetter) Get(_ context.Context, _ uuid.UUID, id uuid.UUID) (domain.CV, error) {
	cv, ok := f.byID[id]
	if !ok {
		return domain.CV{}, domain.ErrCVNotFound
	}
	return cv, nil
}

type fakeTemplateDownloader struct {
	content map[string][]byte
}

func (f fakeTemplateDownloader) Download(_ context.Context, path string) ([]byte, error) {
	return f.content[path], nil
}

type fakeRenderer struct {
	gotInput domain.RenderInput
	gotPath  string
	writeErr error
}

func (f *fakeRenderer) Render(_ context.Context, input domain.RenderInput, outPath string) error {
	f.gotInput = input
	f.gotPath = outPath
	return f.writeErr
}

func TestRenderCVHandler_FetchesTemplateAndCVThenRenders(t *testing.T) {
	userID := uuid.New()
	templateID := uuid.New()
	cvID := uuid.New()

	template := domain.CVTemplate{ID: templateID, Type: domain.TemplateTypeHandlebars, StoragePath: "p/t.hbs"}
	cv := domain.CV{ID: cvID, Contact: domain.Contact{Name: "Ashley Example"}, Summary: "Engineer."}
	renderer := &fakeRenderer{}

	h := apprender.RenderCVHandler{
		Templates: fakeTemplateGetter{byID: map[uuid.UUID]domain.CVTemplate{templateID: template}},
		CVs:       fakeCVGetter{byID: map[uuid.UUID]domain.CV{cvID: cv}},
		Storage:   fakeTemplateDownloader{content: map[string][]byte{"p/t.hbs": []byte("<h1>{{name}}</h1>")}},
		Renderer:  renderer,
	}

	resp, err := h.Handle(context.Background(), apprender.RenderCVQuery{UserID: userID, TemplateID: templateID, CVID: cvID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.OutPath == "" {
		t.Fatal("expected a non-empty OutPath")
	}
	if renderer.gotInput.TemplateType != domain.TemplateTypeHandlebars {
		t.Fatalf("got TemplateType %q", renderer.gotInput.TemplateType)
	}
	if renderer.gotInput.Template != "<h1>{{name}}</h1>" {
		t.Fatalf("got Template %q, want the downloaded content", renderer.gotInput.Template)
	}

	// The render data must include the CV's real contact name — this
	// is the user's own downloaded document, never stripped (unlike
	// the LLM scoring path).
	data, ok := renderer.gotInput.Data.(map[string]any)
	if !ok {
		t.Fatalf("got Data of type %T, want map[string]any", renderer.gotInput.Data)
	}
	if data["name"] != "Ashley Example" {
		t.Fatalf("got name %v, want the CV's real contact name included", data["name"])
	}
}

func TestRenderCVHandler_TemplateNotOwned_PropagatesNotFound(t *testing.T) {
	h := apprender.RenderCVHandler{
		Templates: fakeTemplateGetter{byID: map[uuid.UUID]domain.CVTemplate{}},
		CVs:       fakeCVGetter{byID: map[uuid.UUID]domain.CV{}},
		Storage:   fakeTemplateDownloader{},
		Renderer:  &fakeRenderer{},
	}

	_, err := h.Handle(context.Background(), apprender.RenderCVQuery{UserID: uuid.New(), TemplateID: uuid.New(), CVID: uuid.New()})
	if err != domain.ErrCVTemplateNotFound {
		t.Fatalf("got %v, want ErrCVTemplateNotFound", err)
	}
}

func TestRenderCVHandler_CVNotOwned_PropagatesNotFound(t *testing.T) {
	templateID := uuid.New()
	h := apprender.RenderCVHandler{
		Templates: fakeTemplateGetter{byID: map[uuid.UUID]domain.CVTemplate{templateID: {ID: templateID}}},
		CVs:       fakeCVGetter{byID: map[uuid.UUID]domain.CV{}},
		Storage:   fakeTemplateDownloader{},
		Renderer:  &fakeRenderer{},
	}

	_, err := h.Handle(context.Background(), apprender.RenderCVQuery{UserID: uuid.New(), TemplateID: templateID, CVID: uuid.New()})
	if err != domain.ErrCVNotFound {
		t.Fatalf("got %v, want ErrCVNotFound", err)
	}
}
