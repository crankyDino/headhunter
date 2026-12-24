package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

type fakeJobGetter struct {
	byID map[uuid.UUID]domain.Job
}

func (f fakeJobGetter) Get(_ context.Context, userID, id uuid.UUID) (domain.Job, error) {
	j, ok := f.byID[id]
	if !ok || j.UserID != userID {
		return domain.Job{}, domain.ErrJobNotFound
	}
	return j, nil
}

func TestGetJob_FullFlow(t *testing.T) {
	userID := uuid.New()
	jobID := uuid.New()

	m := mediator.New()
	mediator.Register[appjobs.GetJobQuery, appjobs.GetJobResponse](m, appjobs.GetJobHandler{
		Jobs: fakeJobGetter{byID: map[uuid.UUID]domain.Job{
			jobID: {ID: jobID, UserID: userID, Status: domain.JobStatusDone, Result: []byte(`{"fit_score":80}`)},
		}},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodGet, "/jobs/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		ID     string          `json:"id"`
		Status string          `json:"status"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Status != "done" {
		t.Fatalf("got status %q, want done", body.Status)
	}
}

func TestGetJob_AnotherUsersJob_Returns404(t *testing.T) {
	userA, userB := uuid.New(), uuid.New()
	jobID := uuid.New()

	m := mediator.New()
	mediator.Register[appjobs.GetJobQuery, appjobs.GetJobResponse](m, appjobs.GetJobHandler{
		Jobs: fakeJobGetter{byID: map[uuid.UUID]domain.Job{
			jobID: {ID: jobID, UserID: userA, Status: domain.JobStatusPending},
		}},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userB})

	req := httptest.NewRequest(http.MethodGet, "/jobs/"+jobID.String(), nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d — user B must not see user A's job", rec.Code, http.StatusNotFound)
	}
}

func TestGetJob_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[appjobs.GetJobQuery, appjobs.GetJobResponse](m, appjobs.GetJobHandler{Jobs: fakeJobGetter{byID: map[uuid.UUID]domain.Job{}}})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodGet, "/jobs/"+uuid.New().String(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
