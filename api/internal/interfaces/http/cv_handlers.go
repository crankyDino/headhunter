package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appcv "github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// cvContentRequest is the wire shape for a CV's actual content fields —
// everything except id/label/is_master. Shared between POST /cvs
// (content is optional at creation — a user may create the CV shell
// first and fill it in later via PATCH) and PATCH /cvs/{id}/content.
type cvContentRequest struct {
	Summary    string                   `json:"summary"`
	Experience []domain.ExperienceEntry `json:"experience"`
	Education  []domain.EducationEntry  `json:"education"`
	Skills     []string                 `json:"skills"`
	Contact    domain.Contact           `json:"contact"`
	References []domain.Reference       `json:"references"`
}

func (r cvContentRequest) toCV() domain.CV {
	return domain.CV{
		Summary:    r.Summary,
		Experience: r.Experience,
		Education:  r.Education,
		Skills:     r.Skills,
		Contact:    r.Contact,
		References: r.References,
	}
}

// createCVRequest is the wire shape for POST /cvs: a label/is_master
// shell plus, optionally, the full CV content up front.
type createCVRequest struct {
	Label    string `json:"label"`
	IsMaster bool   `json:"is_master"`
	cvContentRequest
}

func createCVHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		var req createCVRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		cv := req.toCV()
		cv.Label = req.Label
		cv.IsMaster = req.IsMaster

		resp, err := mediator.Send[appcv.CreateCommand, appcv.CreateResponse](r.Context(), m, appcv.CreateCommand{
			UserID: userID,
			CV:     cv,
		})
		if err != nil {
			writeCVError(w, "cvs: create", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]domain.CV{"cv": resp.CV})
	}
}

func updateCVContentHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid cv id", http.StatusBadRequest)
			return
		}

		var req cvContentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appcv.UpdateContentCommand, appcv.UpdateContentResponse](r.Context(), m, appcv.UpdateContentCommand{
			UserID: userID, ID: id, CV: req.toCV(),
		})
		if err != nil {
			writeCVError(w, "cvs: update content", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.CV{"cv": resp.CV})
	}
}

func listCVsHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[appcv.ListQuery, appcv.ListResponse](r.Context(), m, appcv.ListQuery{UserID: userID})
		if err != nil {
			writeCVError(w, "cvs: list", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]domain.CV{"cvs": resp.CVs})
	}
}

func getCVHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid cv id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appcv.GetQuery, appcv.GetResponse](r.Context(), m, appcv.GetQuery{UserID: userID, ID: id})
		if err != nil {
			writeCVError(w, "cvs: get", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.CV{"cv": resp.CV})
	}
}

// writeCVError maps domain sentinel errors to the HTTP status a client
// should see. ErrCVNotFound always becomes 404, whether the CV genuinely
// doesn't exist or belongs to another user — the response must never
// distinguish those two cases (see AGENTS.md rule 3). context identifies
// which handler called this, for the log line on the fallback 500 path.
func writeCVError(w http.ResponseWriter, context string, err error) {
	switch {
	case errors.Is(err, domain.ErrCVNotFound):
		http.Error(w, "cv not found", http.StatusNotFound)
	case errors.Is(err, domain.ErrCVLimitReached), errors.Is(err, domain.ErrMultipleMasterCVs):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		writeInternalError(w, context, err)
	}
}
