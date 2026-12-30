package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	appsp "github.com/crankyDino/headhunter/api/internal/application/searchprofile"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// searchProfileRequest is the wire shape for POST and PATCH
// /search-profiles. All fields are optional on PATCH — the handler
// fetches the existing profile first and applies only what's given.
type searchProfileRequest struct {
	Name        *string  `json:"name"`
	RoleSlugs   []string `json:"role_slugs"`
	Location    *string  `json:"location"`
	RemoteTypes []string `json:"remote_types"`
	MinSalary   *int     `json:"min_salary"`
	Keywords    []string `json:"keywords"`
	Exclusions  []string `json:"exclusions"`
}

func (r searchProfileRequest) toDomain(base domain.SearchProfile) domain.SearchProfile {
	p := base
	if r.Name != nil {
		p.Name = *r.Name
	}
	if r.RoleSlugs != nil {
		p.RoleSlugs = r.RoleSlugs
	}
	if r.Location != nil {
		p.Location = *r.Location
	}
	if r.RemoteTypes != nil {
		p.RemoteTypes = make([]domain.RemoteType, len(r.RemoteTypes))
		for i, t := range r.RemoteTypes {
			p.RemoteTypes[i] = domain.RemoteType(t)
		}
	}
	if r.MinSalary != nil {
		p.MinSalary = r.MinSalary
	}
	if r.Keywords != nil {
		p.Keywords = r.Keywords
	}
	if r.Exclusions != nil {
		p.Exclusions = r.Exclusions
	}
	return p
}

func createSearchProfileHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		var req searchProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appsp.CreateCommand, appsp.CreateResponse](r.Context(), m, appsp.CreateCommand{
			UserID:  userID,
			Profile: req.toDomain(domain.SearchProfile{}),
		})
		if err != nil {
			writeSearchProfileError(w, "search-profiles: create", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]domain.SearchProfile{"profile": resp.Profile})
	}
}

func listSearchProfilesHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[appsp.ListQuery, appsp.ListResponse](r.Context(), m, appsp.ListQuery{UserID: userID})
		if err != nil {
			writeSearchProfileError(w, "search-profiles: list", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]domain.SearchProfile{"profiles": resp.Profiles})
	}
}

func getSearchProfileHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid search profile id", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appsp.GetQuery, appsp.GetResponse](r.Context(), m, appsp.GetQuery{UserID: userID, ID: id})
		if err != nil {
			writeSearchProfileError(w, "search-profiles: get", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.SearchProfile{"profile": resp.Profile})
	}
}

func updateSearchProfileHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid search profile id", http.StatusBadRequest)
			return
		}

		existing, err := mediator.Send[appsp.GetQuery, appsp.GetResponse](r.Context(), m, appsp.GetQuery{UserID: userID, ID: id})
		if err != nil {
			writeSearchProfileError(w, "search-profiles: update (lookup existing)", err)
			return
		}

		var req searchProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[appsp.UpdateCommand, appsp.UpdateResponse](r.Context(), m, appsp.UpdateCommand{
			UserID:  userID,
			ID:      id,
			Profile: req.toDomain(existing.Profile),
		})
		if err != nil {
			writeSearchProfileError(w, "search-profiles: update", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]domain.SearchProfile{"profile": resp.Profile})
	}
}

func deleteSearchProfileHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := UserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		id, err := uuid.Parse(r.PathValue("id"))
		if err != nil {
			http.Error(w, "invalid search profile id", http.StatusBadRequest)
			return
		}

		_, err = mediator.Send[appsp.DeleteCommand, appsp.DeleteResponse](r.Context(), m, appsp.DeleteCommand{UserID: userID, ID: id})
		if err != nil {
			writeSearchProfileError(w, "search-profiles: delete", err)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

// writeSearchProfileError maps domain sentinel errors to the HTTP
// status a client should see. context identifies which handler called
// this, for the log line on the fallback 500 path.
func writeSearchProfileError(w http.ResponseWriter, context string, err error) {
	if errors.Is(err, domain.ErrSearchProfileNotFound) {
		http.Error(w, "search profile not found", http.StatusNotFound)
		return
	}
	writeInternalError(w, context, err)
}
