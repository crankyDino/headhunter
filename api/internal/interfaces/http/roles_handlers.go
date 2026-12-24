package httpapi

import (
	"encoding/json"
	"net/http"

	approles "github.com/crankyDino/headhunter/api/internal/application/roles"
	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func listRolesHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserIDFromContext(r.Context()); !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		resp, err := mediator.Send[approles.ListRolesQuery, approles.ListRolesResponse](r.Context(), m, approles.ListRolesQuery{})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]domain.Role{"roles": resp.Roles})
	}
}

func suggestRolesHandler(m *mediator.Mediator) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := UserIDFromContext(r.Context()); !ok {
			http.Error(w, "missing authenticated user", http.StatusUnauthorized)
			return
		}

		q := r.URL.Query().Get("q")
		if q == "" {
			http.Error(w, "missing required query parameter: q", http.StatusBadRequest)
			return
		}

		resp, err := mediator.Send[approles.SuggestRolesQuery, approles.SuggestRolesResponse](r.Context(), m, approles.SuggestRolesQuery{FreeText: q})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string][]domain.Role{"roles": resp.Roles})
	}
}
