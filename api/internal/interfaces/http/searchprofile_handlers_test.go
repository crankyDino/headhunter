package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appsp "github.com/crankyDino/headhunter/api/internal/application/searchprofile"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeSearchProfileRepository struct {
	byUser map[uuid.UUID][]domain.SearchProfile
}

func newFakeSearchProfileRepository() *fakeSearchProfileRepository {
	return &fakeSearchProfileRepository{byUser: make(map[uuid.UUID][]domain.SearchProfile)}
}

func (f *fakeSearchProfileRepository) Create(_ context.Context, userID uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
	p.ID = uuid.New()
	f.byUser[userID] = append(f.byUser[userID], p)
	return p, nil
}

func (f *fakeSearchProfileRepository) Get(_ context.Context, userID, id uuid.UUID) (domain.SearchProfile, error) {
	for _, p := range f.byUser[userID] {
		if p.ID == id {
			return p, nil
		}
	}
	return domain.SearchProfile{}, domain.ErrSearchProfileNotFound
}

func (f *fakeSearchProfileRepository) List(_ context.Context, userID uuid.UUID) ([]domain.SearchProfile, error) {
	return f.byUser[userID], nil
}

func (f *fakeSearchProfileRepository) Update(_ context.Context, userID, id uuid.UUID, p domain.SearchProfile) (domain.SearchProfile, error) {
	profiles := f.byUser[userID]
	for i, existing := range profiles {
		if existing.ID == id {
			p.ID = id
			profiles[i] = p
			return p, nil
		}
	}
	return domain.SearchProfile{}, domain.ErrSearchProfileNotFound
}

func (f *fakeSearchProfileRepository) ListAll(context.Context) ([]domain.OwnedSearchProfile, error) {
	panic("not used by these tests")
}

func (f *fakeSearchProfileRepository) Delete(_ context.Context, userID, id uuid.UUID) error {
	profiles := f.byUser[userID]
	for i, existing := range profiles {
		if existing.ID == id {
			f.byUser[userID] = append(profiles[:i], profiles[i+1:]...)
			return nil
		}
	}
	return domain.ErrSearchProfileNotFound
}

func newSearchProfileTestRouter(repo domain.SearchProfileRepository, verifier domain.TokenVerifier) http.Handler {
	m := mediator.New()
	mediator.Register[appsp.CreateCommand, appsp.CreateResponse](m, appsp.CreateHandler{Repo: repo})
	mediator.Register[appsp.ListQuery, appsp.ListResponse](m, appsp.ListHandler{Repo: repo})
	mediator.Register[appsp.GetQuery, appsp.GetResponse](m, appsp.GetHandler{Repo: repo})
	mediator.Register[appsp.UpdateCommand, appsp.UpdateResponse](m, appsp.UpdateHandler{Repo: repo})
	mediator.Register[appsp.DeleteCommand, appsp.DeleteResponse](m, appsp.DeleteHandler{Repo: repo})
	return httpapi.NewRouter(m, verifier)
}

func TestSearchProfiles_FullCRUDLifecycle(t *testing.T) {
	userID := uuid.New()
	router := newSearchProfileTestRouter(newFakeSearchProfileRepository(), fakeVerifier{userID: userID})

	// Create
	createReq := httptest.NewRequest(http.MethodPost, "/search-profiles", bytes.NewBufferString(
		`{"name":"My feed","role_slugs":["backend-engineer"],"location":"Cape Town","remote_types":["remote"],"min_salary":50000,"keywords":["go"],"exclusions":["php"]}`,
	))
	createReq.Header.Set("Authorization", "Bearer token")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create: got status %d, want %d, body %s", createRec.Code, http.StatusCreated, createRec.Body.String())
	}
	var created struct {
		Profile domain.SearchProfile `json:"profile"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.Profile.ID == uuid.Nil || created.Profile.Name != "My feed" {
		t.Fatalf("got %+v, want a created profile with name 'My feed'", created.Profile)
	}

	// List
	listReq := httptest.NewRequest(http.MethodGet, "/search-profiles", nil)
	listReq.Header.Set("Authorization", "Bearer token")
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list: got status %d, want %d", listRec.Code, http.StatusOK)
	}

	// Get
	getReq := httptest.NewRequest(http.MethodGet, "/search-profiles/"+created.Profile.ID.String(), nil)
	getReq.Header.Set("Authorization", "Bearer token")
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get: got status %d, want %d, body %s", getRec.Code, http.StatusOK, getRec.Body.String())
	}

	// Update
	updateReq := httptest.NewRequest(http.MethodPatch, "/search-profiles/"+created.Profile.ID.String(), bytes.NewBufferString(
		`{"name":"Renamed feed"}`,
	))
	updateReq.Header.Set("Authorization", "Bearer token")
	updateRec := httptest.NewRecorder()
	router.ServeHTTP(updateRec, updateReq)
	if updateRec.Code != http.StatusOK {
		t.Fatalf("update: got status %d, want %d, body %s", updateRec.Code, http.StatusOK, updateRec.Body.String())
	}
	var updated struct {
		Profile domain.SearchProfile `json:"profile"`
	}
	if err := json.Unmarshal(updateRec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Profile.Name != "Renamed feed" {
		t.Fatalf("got name %q, want %q", updated.Profile.Name, "Renamed feed")
	}

	// Delete
	deleteReq := httptest.NewRequest(http.MethodDelete, "/search-profiles/"+created.Profile.ID.String(), nil)
	deleteReq.Header.Set("Authorization", "Bearer token")
	deleteRec := httptest.NewRecorder()
	router.ServeHTTP(deleteRec, deleteReq)
	if deleteRec.Code != http.StatusNoContent {
		t.Fatalf("delete: got status %d, want %d, body %s", deleteRec.Code, http.StatusNoContent, deleteRec.Body.String())
	}

	// Confirm it's really gone
	getAfterDeleteReq := httptest.NewRequest(http.MethodGet, "/search-profiles/"+created.Profile.ID.String(), nil)
	getAfterDeleteReq.Header.Set("Authorization", "Bearer token")
	getAfterDeleteRec := httptest.NewRecorder()
	router.ServeHTTP(getAfterDeleteRec, getAfterDeleteReq)
	if getAfterDeleteRec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got status %d, want %d", getAfterDeleteRec.Code, http.StatusNotFound)
	}
}

func TestSearchProfiles_NoAuth_Returns401(t *testing.T) {
	router := newSearchProfileTestRouter(newFakeSearchProfileRepository(), fakeVerifier{})
	req := httptest.NewRequest(http.MethodGet, "/search-profiles", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestSearchProfiles_GetAnotherUsersProfile_Returns404(t *testing.T) {
	repo := newFakeSearchProfileRepository()
	userA, userB := uuid.New(), uuid.New()
	created, err := repo.Create(context.Background(), userA, domain.SearchProfile{Name: "A's feed"})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	router := newSearchProfileTestRouter(repo, fakeVerifier{userID: userB})
	req := httptest.NewRequest(http.MethodGet, "/search-profiles/"+created.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d — user B must not be able to fetch user A's profile", rec.Code, http.StatusNotFound)
	}
}
