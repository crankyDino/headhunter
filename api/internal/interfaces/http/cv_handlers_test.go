package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appcv "github.com/crankyDino/headhunter/api/internal/application/cv"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

// fakeCVRepository is a trivial in-memory domain.CVRepository, scoped by
// userID exactly like the real one — used here to exercise the full
// router -> auth -> mediator -> handler path without a database. Real
// cross-user isolation is proven against the live database in
// internal/infrastructure/db/cvrepository_test.go; this test proves the
// HTTP wiring gets the right userID to the right place.
type fakeCVRepository struct {
	byUser map[uuid.UUID][]domain.CV
}

func newFakeCVRepository() *fakeCVRepository {
	return &fakeCVRepository{byUser: make(map[uuid.UUID][]domain.CV)}
}

func (f *fakeCVRepository) Create(_ context.Context, userID uuid.UUID, c domain.CV) (domain.CV, error) {
	c.ID = uuid.New()
	f.byUser[userID] = append(f.byUser[userID], c)
	return c, nil
}

func (f *fakeCVRepository) Get(_ context.Context, userID, id uuid.UUID) (domain.CV, error) {
	for _, c := range f.byUser[userID] {
		if c.ID == id {
			return c, nil
		}
	}
	return domain.CV{}, domain.ErrCVNotFound
}

func (f *fakeCVRepository) List(_ context.Context, userID uuid.UUID) ([]domain.CV, error) {
	return f.byUser[userID], nil
}

func (f *fakeCVRepository) UpdateLabel(context.Context, uuid.UUID, uuid.UUID, string) (domain.CV, error) {
	panic("not used by this test")
}

func (f *fakeCVRepository) Delete(context.Context, uuid.UUID, uuid.UUID) error {
	panic("not used by this test")
}

func newTestRouter(repo domain.CVRepository, verifier domain.TokenVerifier) http.Handler {
	m := mediator.New()
	mediator.Register[appcv.CreateCommand, appcv.CreateResponse](m, appcv.CreateHandler{Repo: repo})
	mediator.Register[appcv.ListQuery, appcv.ListResponse](m, appcv.ListHandler{Repo: repo})
	mediator.Register[appcv.GetQuery, appcv.GetResponse](m, appcv.GetHandler{Repo: repo})
	return httpapi.NewRouter(m, verifier)
}

func TestCreateCV_NoAuth_Returns401(t *testing.T) {
	router := newTestRouter(newFakeCVRepository(), fakeVerifier{})
	req := httptest.NewRequest(http.MethodPost, "/cvs", bytes.NewBufferString(`{"label":"x"}`))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestCreateCV_ThenListAndGet_RoundTrips(t *testing.T) {
	userID := uuid.New()
	router := newTestRouter(newFakeCVRepository(), fakeVerifier{userID: userID})

	createReq := httptest.NewRequest(http.MethodPost, "/cvs", bytes.NewBufferString(`{"label":"My CV"}`))
	createReq.Header.Set("Authorization", "Bearer token")
	createRec := httptest.NewRecorder()
	router.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("create: got status %d, want %d, body %s", createRec.Code, http.StatusCreated, createRec.Body.String())
	}
	var created struct {
		CV domain.CV `json:"cv"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.CV.ID == uuid.Nil {
		t.Fatal("expected the created CV to have an ID")
	}

	listReq := httptest.NewRequest(http.MethodGet, "/cvs", nil)
	listReq.Header.Set("Authorization", "Bearer token")
	listRec := httptest.NewRecorder()
	router.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("list: got status %d, want %d", listRec.Code, http.StatusOK)
	}
	var listed struct {
		CVs []domain.CV `json:"cvs"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listed); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listed.CVs) != 1 || listed.CVs[0].ID != created.CV.ID {
		t.Fatalf("got %+v, want exactly the created CV", listed.CVs)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/cvs/"+created.CV.ID.String(), nil)
	getReq.Header.Set("Authorization", "Bearer token")
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("get: got status %d, want %d, body %s", getRec.Code, http.StatusOK, getRec.Body.String())
	}
}

func TestGetCV_AnotherUsersCV_Returns404NotSomeoneElsesData(t *testing.T) {
	repo := newFakeCVRepository()
	userA, userB := uuid.New(), uuid.New()

	created, err := repo.Create(context.Background(), userA, domain.CV{Label: "A's CV"})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	router := newTestRouter(repo, fakeVerifier{userID: userB})
	req := httptest.NewRequest(http.MethodGet, "/cvs/"+created.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d — user B must not be able to fetch user A's CV", rec.Code, http.StatusNotFound)
	}
}

func TestCreateCV_InvalidJSON_Returns400(t *testing.T) {
	router := newTestRouter(newFakeCVRepository(), fakeVerifier{userID: uuid.New()})
	req := httptest.NewRequest(http.MethodPost, "/cvs", bytes.NewBufferString(`not json`))
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
