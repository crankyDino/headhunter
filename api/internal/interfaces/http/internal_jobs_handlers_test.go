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

const testTriggerSecret = "test-trigger-secret"

// fakeQueueRepo is a FIFO domain.JobRepository: ClaimNext pops pending
// jobs, Complete/Fail just record. Only the claim/complete/fail half of
// the interface is exercised here.
type fakeQueueRepo struct {
	pending []domain.Job
	claims  int
	done    int
}

func (f *fakeQueueRepo) Enqueue(context.Context, uuid.UUID, domain.JobType, []byte) (domain.Job, error) {
	panic("not used")
}
func (f *fakeQueueRepo) Get(context.Context, uuid.UUID, uuid.UUID) (domain.Job, error) {
	panic("not used")
}
func (f *fakeQueueRepo) ClaimNext(context.Context) (domain.Job, error) {
	if len(f.pending) == 0 {
		return domain.Job{}, domain.ErrNoPendingJob
	}
	f.claims++
	j := f.pending[0]
	f.pending = f.pending[1:]
	return j, nil
}
func (f *fakeQueueRepo) Complete(context.Context, uuid.UUID, []byte) error { f.done++; return nil }
func (f *fakeQueueRepo) Fail(context.Context, uuid.UUID, string) error     { f.done++; return nil }

type stubScoreCVs struct{ domain.CVRepository }

func (stubScoreCVs) Get(context.Context, uuid.UUID, uuid.UUID) (domain.CV, error) {
	return domain.CV{}, nil
}

type stubScoreListings struct{ domain.ListingRepository }

func (stubScoreListings) Get(context.Context, uuid.UUID) (domain.Listing, error) {
	return domain.Listing{}, nil
}

type stubScorer struct{}

func (stubScorer) ScoreAlignment(context.Context, domain.CV, domain.Listing) (domain.AlignmentScore, error) {
	return domain.AlignmentScore{FitScore: 70}, nil
}

func pendingScoreJobs(t *testing.T, n int) []domain.Job {
	t.Helper()
	out := make([]domain.Job, n)
	for i := range out {
		payload, err := json.Marshal(appjobs.ScorePayload{CVID: uuid.New(), ListingID: uuid.New()})
		if err != nil {
			t.Fatal(err)
		}
		out[i] = domain.Job{ID: uuid.New(), UserID: uuid.New(), Type: domain.JobTypeScore, Payload: payload}
	}
	return out
}

// newInternalJobsRouter wires the real ProcessBatchHandler + shared
// Processor against an in-memory queue, so these tests exercise the
// exact claim-and-run code path cmd/worker uses.
func newInternalJobsRouter(t *testing.T, secret string, queue *fakeQueueRepo) http.Handler {
	t.Helper()
	m := mediator.New()
	mediator.Register[appjobs.ProcessBatchCommand, appjobs.ProcessBatchResponse](m, appjobs.ProcessBatchHandler{
		Processor: appjobs.Processor{
			Jobs:     queue,
			CVs:      stubScoreCVs{},
			Listings: stubScoreListings{},
			Scorer:   stubScorer{},
		},
	})
	return httpapi.NewRouter(m, fakeVerifier{}, httpapi.WithInternalTriggerSecret(secret))
}

type processBody struct {
	Claimed   int `json:"claimed"`
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	Results   []struct {
		JobID  string `json:"job_id"`
		Type   string `json:"type"`
		Status string `json:"status"`
	} `json:"results"`
}

func postProcess(t *testing.T, router http.Handler, target, secret string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, nil)
	if secret != "" {
		req.Header.Set("X-Internal-Trigger-Secret", secret)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestProcessJobs_SecretUnset_EndpointDisabled(t *testing.T) {
	queue := &fakeQueueRepo{pending: pendingScoreJobs(t, 1)}
	router := newInternalJobsRouter(t, "", queue)

	// Even a request carrying *some* header value (including an empty
	// one matching the empty config) must not get through.
	for _, header := range []string{"", "anything"} {
		rec := postProcess(t, router, "/internal/jobs/process", header)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("header %q: got status %d, want %d — unset secret must fail closed", header, rec.Code, http.StatusNotFound)
		}
	}
	if queue.claims != 0 {
		t.Fatal("disabled endpoint must not claim any job")
	}
}

func TestProcessJobs_SecretUnset_WithoutOption_EndpointDisabled(t *testing.T) {
	// A router built the old way (no option at all) must also have the
	// endpoint disabled, not open.
	m := mediator.New()
	router := httpapi.NewRouter(m, fakeVerifier{})

	rec := postProcess(t, router, "/internal/jobs/process", "anything")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestProcessJobs_MissingOrWrongSecret_Returns401(t *testing.T) {
	cases := map[string]string{
		"missing":      "",
		"wrong":        "not-the-secret",
		"prefix":       testTriggerSecret[:5],
		"with-suffix":  testTriggerSecret + "x",
		"bearer-style": "Bearer " + testTriggerSecret,
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			queue := &fakeQueueRepo{pending: pendingScoreJobs(t, 1)}
			router := newInternalJobsRouter(t, testTriggerSecret, queue)

			rec := postProcess(t, router, "/internal/jobs/process", header)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
			}
			if queue.claims != 0 {
				t.Fatal("rejected request must not claim any job")
			}
		})
	}
}

func TestProcessJobs_SupabaseBearerTokenIsNotEnough(t *testing.T) {
	// A valid *user* JWT must not unlock a system endpoint.
	queue := &fakeQueueRepo{pending: pendingScoreJobs(t, 1)}
	m := mediator.New()
	mediator.Register[appjobs.ProcessBatchCommand, appjobs.ProcessBatchResponse](m, appjobs.ProcessBatchHandler{
		Processor: appjobs.Processor{Jobs: queue},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: uuid.New()}, httpapi.WithInternalTriggerSecret(testTriggerSecret))

	req := httptest.NewRequest(http.MethodPost, "/internal/jobs/process", nil)
	req.Header.Set("Authorization", "Bearer valid-user-token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestProcessJobs_Success_ReturnsSummary(t *testing.T) {
	jobsIn := pendingScoreJobs(t, 2)
	queue := &fakeQueueRepo{pending: append([]domain.Job(nil), jobsIn...)}
	router := newInternalJobsRouter(t, testTriggerSecret, queue)

	rec := postProcess(t, router, "/internal/jobs/process", testTriggerSecret)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("got Content-Type %q, want application/json", ct)
	}
	var body processBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Claimed != 2 || body.Succeeded != 2 || body.Failed != 0 || len(body.Results) != 2 {
		t.Fatalf("got %+v, want claimed=2 succeeded=2 failed=0 with 2 results", body)
	}
	for i, r := range body.Results {
		if r.JobID != jobsIn[i].ID.String() || r.Type != "score" || r.Status != "succeeded" {
			t.Fatalf("result %d: got %+v, want {%s score succeeded}", i, r, jobsIn[i].ID)
		}
	}
	if queue.done != 2 {
		t.Fatalf("got %d jobs written back, want 2", queue.done)
	}
}

func TestProcessJobs_EmptyQueue_ReturnsZeroSummaryWithEmptyResults(t *testing.T) {
	router := newInternalJobsRouter(t, testTriggerSecret, &fakeQueueRepo{})

	rec := postProcess(t, router, "/internal/jobs/process", testTriggerSecret)
	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusOK)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if string(raw["claimed"]) != "0" || string(raw["results"]) != "[]" {
		t.Fatalf("got body %s, want claimed=0 and results=[] (not null)", rec.Body.String())
	}
}

func TestProcessJobs_Limit(t *testing.T) {
	cases := []struct {
		name        string
		query       string
		pending     int
		wantClaimed int
	}{
		{"explicit limit respected", "?limit=2", 4, 2},
		{"default limit is 5", "", 7, 5},
		{"limit above hard max is capped at 20", "?limit=50", 25, 20},
		{"limit larger than queue drains queue", "?limit=10", 3, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			queue := &fakeQueueRepo{pending: pendingScoreJobs(t, tc.pending)}
			router := newInternalJobsRouter(t, testTriggerSecret, queue)

			rec := postProcess(t, router, "/internal/jobs/process"+tc.query, testTriggerSecret)
			if rec.Code != http.StatusOK {
				t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
			}
			var body processBody
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if queue.claims != tc.wantClaimed || body.Claimed != tc.wantClaimed {
				t.Fatalf("got %d claims (body.claimed=%d), want %d", queue.claims, body.Claimed, tc.wantClaimed)
			}
		})
	}
}

func TestProcessJobs_InvalidLimit_Returns400(t *testing.T) {
	for _, q := range []string{"?limit=0", "?limit=-1", "?limit=abc", "?limit="} {
		t.Run(q, func(t *testing.T) {
			queue := &fakeQueueRepo{pending: pendingScoreJobs(t, 1)}
			router := newInternalJobsRouter(t, testTriggerSecret, queue)

			rec := postProcess(t, router, "/internal/jobs/process"+q, testTriggerSecret)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("got status %d, want %d", rec.Code, http.StatusBadRequest)
			}
			if queue.claims != 0 {
				t.Fatal("invalid limit must not claim any job")
			}
		})
	}
}

func TestProcessJobs_WrongMethod_Returns405(t *testing.T) {
	router := newInternalJobsRouter(t, testTriggerSecret, &fakeQueueRepo{})

	req := httptest.NewRequest(http.MethodGet, "/internal/jobs/process", nil)
	req.Header.Set("X-Internal-Trigger-Secret", testTriggerSecret)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestRequireInternalTriggerSecret_EmptySecret_FailsClosed(t *testing.T) {
	// Second line of defence, independent of NewRouter skipping the
	// route: the middleware itself must never treat "" as "no auth".
	called := false
	h := httpapi.RequireInternalTriggerSecret("")(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))

	for _, header := range []string{"", "anything"} {
		req := httptest.NewRequest(http.MethodPost, "/internal/jobs/process", nil)
		req.Header.Set(httpapi.InternalTriggerSecretHeader, header)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("header %q: got status %d, want %d", header, rec.Code, http.StatusNotFound)
		}
	}
	if called {
		t.Fatal("next handler must never run with an empty configured secret")
	}
}
