package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type jobResponseBody struct {
	ID     string          `json:"id"`
	Type   string          `json:"type"`
	Status string          `json:"status"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  string          `json:"error,omitempty"`
}

func getJobHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid job id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appjobs.GetJobQuery, appjobs.GetJobResponse](r.Context(), m, appjobs.GetJobQuery{UserID: userID, ID: id})
		if err != nil {
			if errors.Is(err, domain.ErrJobNotFound) {
				http.Error(w, "not found", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		var result json.RawMessage
		if len(resp.Job.Result) > 0 {
			result = resp.Job.Result
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jobResponseBody{
			ID:     resp.Job.ID.String(),
			Type:   string(resp.Job.Type),
			Status: string(resp.Job.Status),
			Result: result,
			Error:  resp.Job.Error,
		})
	}
}
