package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/google/uuid"

	appcvt "github.com/crankyDino/headhunter/api/internal/application/cvtemplate"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// cvTemplateResponseBody mirrors domain.CVTemplate with JSON tags.
// StoragePath is deliberately omitted — it's an internal Storage key,
// never surfaced to the client.
type cvTemplateResponseBody struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

func toCVTemplateResponseBody(t domain.CVTemplate) cvTemplateResponseBody {
	return cvTemplateResponseBody{ID: t.ID.String(), Name: t.Name, Type: string(t.Type)}
}

const maxCVTemplateUploadBytes = 10 << 20 // 10 MiB — templates are small text/handlebars files

func uploadCVTemplateHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		if err := r.ParseMultipartForm(maxCVTemplateUploadBytes); err != nil {
			http.Error(w, "invalid multipart form", http.StatusBadRequest)
			return
		}
		name := r.FormValue("name")
		templateType := domain.TemplateType(r.FormValue("template_type"))
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "missing file field", http.StatusBadRequest)
			return
		}
		defer func() { _ = file.Close() }()

		body, err := io.ReadAll(file)
		if err != nil {
			http.Error(w, "failed to read uploaded file", http.StatusBadRequest)
			return
		}
		contentType := header.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/octet-stream"
		}

		resp, err := mediator.Send[appcvt.UploadCommand, appcvt.TemplateResponse](r.Context(), m, appcvt.UploadCommand{
			UserID:      userID,
			Name:        name,
			Type:        templateType,
			ContentType: contentType,
			Body:        body,
		})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(toCVTemplateResponseBody(resp.Template))
	}
}

func listCVTemplatesHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[appcvt.ListQuery, appcvt.ListResponse](r.Context(), m, appcvt.ListQuery{UserID: userID})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		bodies := make([]cvTemplateResponseBody, 0, len(resp.Templates))
		for _, t := range resp.Templates {
			bodies = append(bodies, toCVTemplateResponseBody(t))
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]cvTemplateResponseBody{"templates": bodies})
	}
}

func deleteCVTemplateHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid cv template id", http.StatusBadRequest)
			return
		}

		_, err = mediator.Send[appcvt.DeleteCommand, appcvt.DeleteResponse](r.Context(), m, appcvt.DeleteCommand{UserID: userID, ID: id})
		if err != nil {
			if errors.Is(err, domain.ErrCVTemplateNotFound) {
				http.Error(w, "cv template not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
