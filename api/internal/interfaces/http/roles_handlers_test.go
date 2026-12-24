package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	approles "github.com/crankyDino/headhunter/api/internal/application/roles"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
	"github.com/google/uuid"
)

type fakeRolesRepo struct {
	roles []domain.Role
}

func (f fakeRolesRepo) ListAll(context.Context) ([]domain.Role, error) {
	return f.roles, nil
}

func TestListRoles_FullFlow(t *testing.T) {
	m := mediator.New()
	mediator.Register[approles.ListRolesQuery, approles.ListRolesResponse](m, approles.ListRolesHandler{
		Roles: fakeRolesRepo{roles: []domain.Role{{Slug: "backend-engineer", Label: "Backend Engineer"}}},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: uuid.New()})

	req := httptest.NewRequest(http.MethodGet, "/roles", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Roles []domain.Role `json:"roles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Roles) != 1 || body.Roles[0].Slug != "backend-engineer" {
		t.Fatalf("got %+v", body)
	}
}

func TestListRoles_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[approles.ListRolesQuery, approles.ListRolesResponse](m, approles.ListRolesHandler{Roles: fakeRolesRepo{}})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodGet, "/roles", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want 401", rec.Code)
	}
}

func TestSuggestRoles_FullFlow(t *testing.T) {
	m := mediator.New()
	mediator.Register[approles.SuggestRolesQuery, approles.SuggestRolesResponse](m, approles.SuggestRolesHandler{
		Roles: fakeRolesRepo{roles: []domain.Role{
			{Slug: "backend-engineer", Label: "Backend Engineer", Aliases: []string{"backend developer"}},
		}},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: uuid.New()})

	req := httptest.NewRequest(http.MethodGet, "/roles/suggest?q=Senior+Backend+Developer", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, body %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Roles []domain.Role `json:"roles"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Roles) != 1 || body.Roles[0].Slug != "backend-engineer" {
		t.Fatalf("got %+v, want backend-engineer matched via alias", body)
	}
}

func TestSuggestRoles_MissingQuery_Returns400(t *testing.T) {
	m := mediator.New()
	mediator.Register[approles.SuggestRolesQuery, approles.SuggestRolesResponse](m, approles.SuggestRolesHandler{Roles: fakeRolesRepo{}})
	router := httpapi.NewRouter(m, fakeVerifier{userID: uuid.New()})

	req := httptest.NewRequest(http.MethodGet, "/roles/suggest", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want 400", rec.Code)
	}
}
