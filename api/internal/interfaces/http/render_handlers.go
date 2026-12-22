package httpapi

import (
	"errors"
	"io"
	"net/http"
	"os"

	"github.com/google/uuid"

	apprender "github.com/crankyDino/headhunter/api/internal/application/render"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func renderCVHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		templateID, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid cv template id", http.StatusBadRequest)
			return
		}
		cvIDStr := r.URL.Query().Get("cv_id")
		if cvIDStr == "" {
			http.Error(w, "cv_id query parameter is required", http.StatusBadRequest)
			return
		}
		cvID, err := uuid.Parse(cvIDStr)
		if err != nil {
			http.Error(w, "invalid cv_id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[apprender.RenderCVQuery, apprender.RenderCVResponse](r.Context(), m, apprender.RenderCVQuery{
			UserID: userID, TemplateID: templateID, CVID: cvID,
		})
		if err != nil {
			if errors.Is(err, domain.ErrCVTemplateNotFound) || errors.Is(err, domain.ErrCVNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		// The rendered file is a one-shot temp artifact (on-demand
		// generation, never stored) — always remove it once streamed,
		// success or failure.
		defer func() { _ = os.Remove(resp.OutPath) }()

		f, err := os.Open(resp.OutPath)
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		defer func() { _ = f.Close() }()

		if resp.TemplateType == domain.TemplateTypeHandlebars {
			w.Header().Set("Content-Type", "application/pdf")
		} else {
			w.Header().Set("Content-Type", "text/plain")
		}
		w.Header().Set("Content-Disposition", `attachment; filename="cv"`)
		_, _ = io.Copy(w, f)
	}
}
