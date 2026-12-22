// Package render holds the "render my CV against this template" use
// case — the on-demand generation the spec requires: a tailored CV
// is rendered only when downloaded or submitted, never pre-generated
// and stored.
package render

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type templateGetter interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.CVTemplate, error)
}

type cvGetter interface {
	Get(ctx context.Context, userID, id uuid.UUID) (domain.CV, error)
}

type templateDownloader interface {
	Download(ctx context.Context, path string) ([]byte, error)
}

type RenderCVQuery struct {
	UserID     uuid.UUID
	TemplateID uuid.UUID
	CVID       uuid.UUID
}

type RenderCVResponse struct {
	// OutPath is the local filesystem path of the rendered document —
	// the caller (HTTP layer) is responsible for streaming it to the
	// client and removing it afterward.
	OutPath      string
	TemplateType domain.TemplateType
}

// RenderCVHandler fetches the caller's own template and CV (ownership
// enforced on both, same ErrXNotFound pattern as every other
// endpoint), downloads the raw template from Storage, builds the
// render data from the CV with real contact details included — this
// is the document the user downloads/submits, never run through
// StripForLLM — and calls the rendering worker.
type RenderCVHandler struct {
	Templates templateGetter
	CVs       cvGetter
	Storage   templateDownloader
	Renderer  domain.DocumentRenderer
}

func (h RenderCVHandler) Handle(ctx context.Context, q RenderCVQuery) (RenderCVResponse, error) {
	template, err := h.Templates.Get(ctx, q.UserID, q.TemplateID)
	if err != nil {
		return RenderCVResponse{}, err
	}
	cv, err := h.CVs.Get(ctx, q.UserID, q.CVID)
	if err != nil {
		return RenderCVResponse{}, err
	}

	templateBytes, err := h.Storage.Download(ctx, template.StoragePath)
	if err != nil {
		return RenderCVResponse{}, fmt.Errorf("render: download template: %w", err)
	}

	ext := ".txt"
	if template.Type == domain.TemplateTypeHandlebars {
		ext = ".pdf"
	}
	outPath := filepath.Join(os.TempDir(), uuid.NewString()+ext)

	err = h.Renderer.Render(ctx, domain.RenderInput{
		TemplateType: template.Type,
		Template:     string(templateBytes),
		Data:         cvToRenderData(cv),
	}, outPath)
	if err != nil {
		return RenderCVResponse{}, fmt.Errorf("render: %w", err)
	}

	return RenderCVResponse{OutPath: outPath, TemplateType: template.Type}, nil
}

// cvToRenderData flattens domain.CV into the shape CV templates
// address by name ({{name}}, {{summary}}, ...). This is the one and
// only place contact details are included in a worker payload —
// correct here, because unlike domain.AlignmentScorer's LLM payload,
// this document is the thing the user downloads and submits to an
// employer themselves.
func cvToRenderData(cv domain.CV) map[string]any {
	experience := make([]map[string]any, 0, len(cv.Experience))
	for _, e := range cv.Experience {
		experience = append(experience, map[string]any{
			"employer":  e.Employer,
			"title":     e.Title,
			"startDate": e.StartDate,
			"endDate":   e.EndDate,
			"bullets":   e.Bullets,
		})
	}
	education := make([]map[string]any, 0, len(cv.Education))
	for _, e := range cv.Education {
		education = append(education, map[string]any{
			"institution": e.Institution,
			"degree":      e.Degree,
			"field":       e.Field,
			"startDate":   e.StartDate,
			"endDate":     e.EndDate,
		})
	}
	return map[string]any{
		"name":       cv.Contact.Name,
		"email":      cv.Contact.Email,
		"phone":      cv.Contact.Phone,
		"address":    cv.Contact.Address,
		"summary":    cv.Summary,
		"skills":     cv.Skills,
		"experience": experience,
		"education":  education,
	}
}
