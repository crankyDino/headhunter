package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appjobs "github.com/crankyDino/headhunter/api/internal/application/jobs"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func TestTailorCV_EnqueuesJobAndReturns202(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()
	jobID := uuid.New()

	m := mediator.New()
	mediator.Register[appjobs.EnqueueTailorJobCommand, appjobs.EnqueueJobResponse](m, appjobs.EnqueueTailorJobHandler{
		Jobs: fakeJobEnqueuer{jobID: jobID},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+cvID.String()+"/listings/"+listingID.String()+"/tailor", nil)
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

func TestTailorCV_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[appjobs.EnqueueTailorJobCommand, appjobs.EnqueueJobResponse](m, appjobs.EnqueueTailorJobHandler{
		Jobs: fakeJobEnqueuer{jobID: uuid.New()},
	})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+uuid.New().String()+"/listings/"+uuid.New().String()+"/tailor", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}
