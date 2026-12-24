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

// fakeJobEnqueuer is the HTTP layer's own fake — it only needs to prove
// the handler enqueues the right job type and returns its id, not that
// the job actually gets processed (that's cmd/worker's job, proven by
// application/jobs's own tests and the worker's own tests).
type fakeJobEnqueuer struct {
	jobID uuid.UUID
}

func (f fakeJobEnqueuer) Enqueue(_ context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error) {
	return domain.Job{ID: f.jobID, UserID: userID, Type: jobType, Status: domain.JobStatusPending}, nil
}

func TestScoreListing_EnqueuesJobAndReturns202(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()
	jobID := uuid.New()

	m := mediator.New()
	mediator.Register[appjobs.EnqueueScoreJobCommand, appjobs.EnqueueJobResponse](m, appjobs.EnqueueScoreJobHandler{
		Jobs: fakeJobEnqueuer{jobID: jobID},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+cvID.String()+"/listings/"+listingID.String()+"/score", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusAccepted, rec.Body.String())
	}
	var body struct {
		JobID string `json:"job_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.JobID != jobID.String() {
		t.Fatalf("got job_id %q, want %q", body.JobID, jobID.String())
	}
}

func TestScoreListing_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[appjobs.EnqueueScoreJobCommand, appjobs.EnqueueJobResponse](m, appjobs.EnqueueScoreJobHandler{
		Jobs: fakeJobEnqueuer{jobID: uuid.New()},
	})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+uuid.New().String()+"/listings/"+uuid.New().String()+"/score", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
