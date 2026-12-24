package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	apptailoring "github.com/crankyDino/headhunter/api/internal/application/tailoring"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

var errInventedContent = errors.New("tailored CV failed validation")

type fakeCVTailor struct {
	result domain.CV
	err    error
}

func (f fakeCVTailor) TailorCV(context.Context, domain.CV, domain.Listing) (domain.CV, error) {
	return f.result, f.err
}

func TestTailorCV_FullFlow(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()

	m := mediator.New()
	mediator.Register[apptailoring.TailorCVQuery, apptailoring.TailorCVResponse](m, apptailoring.TailorCVHandler{
		CVs:      fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{listingID: {ID: listingID}}},
		Tailor:   fakeCVTailor{result: domain.CV{Summary: "Tailored for this role"}},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+cvID.String()+"/listings/"+listingID.String()+"/tailor", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		CV domain.CV `json:"cv"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.CV.Summary != "Tailored for this role" {
		t.Fatalf("got %+v", body)
	}
}

func TestTailorCV_UnknownCV_Returns404(t *testing.T) {
	userID := uuid.New()
	m := mediator.New()
	mediator.Register[apptailoring.TailorCVQuery, apptailoring.TailorCVResponse](m, apptailoring.TailorCVHandler{
		CVs:      fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{}},
		Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{}},
		Tailor:   fakeCVTailor{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+uuid.New().String()+"/listings/"+uuid.New().String()+"/tailor", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestTailorCV_NoAuth_Returns401(t *testing.T) {
	m := mediator.New()
	mediator.Register[apptailoring.TailorCVQuery, apptailoring.TailorCVResponse](m, apptailoring.TailorCVHandler{
		CVs: fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{}}, Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{}}, Tailor: fakeCVTailor{},
	})
	router := httpapi.NewRouter(m, fakeVerifier{})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+uuid.New().String()+"/listings/"+uuid.New().String()+"/tailor", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestTailorCV_TailorRejectsInventedContent_Returns500(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()
	m := mediator.New()
	mediator.Register[apptailoring.TailorCVQuery, apptailoring.TailorCVResponse](m, apptailoring.TailorCVHandler{
		CVs:      fakeScoringCVRepo{byID: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Listings: fakeScoringListingRepo{byID: map[uuid.UUID]domain.Listing{listingID: {ID: listingID}}},
		Tailor:   fakeCVTailor{err: errInventedContent},
	})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodPost, "/cvs/"+cvID.String()+"/listings/"+listingID.String()+"/tailor", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d — a rejected/invented tailoring result must never look like success", rec.Code, http.StatusInternalServerError)
	}
}
