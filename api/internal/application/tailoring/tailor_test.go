package tailoring_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/tailoring"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeCVGetter struct {
	cvs map[uuid.UUID]domain.CV
}

func (f fakeCVGetter) Get(_ context.Context, userID, id uuid.UUID) (domain.CV, error) {
	cv, ok := f.cvs[id]
	if !ok {
		return domain.CV{}, domain.ErrCVNotFound
	}
	_ = userID
	return cv, nil
}

type fakeListingGetter struct {
	listings map[uuid.UUID]domain.Listing
}

func (f fakeListingGetter) Get(_ context.Context, id uuid.UUID) (domain.Listing, error) {
	l, ok := f.listings[id]
	if !ok {
		return domain.Listing{}, domain.ErrListingNotFound
	}
	return l, nil
}

type fakeTailor struct {
	result     domain.CV
	err        error
	gotCV      domain.CV
	gotListing domain.Listing
}

func (f *fakeTailor) TailorCV(_ context.Context, cv domain.CV, listing domain.Listing) (domain.CV, error) {
	f.gotCV = cv
	f.gotListing = listing
	return f.result, f.err
}

func TestTailorCVHandler_FetchesCVAndListingThenTailors(t *testing.T) {
	userID := uuid.New()
	cvID := uuid.New()
	listingID := uuid.New()
	cv := domain.CV{ID: cvID, Label: "Master"}
	listing := domain.Listing{ID: listingID, Title: "Go Engineer"}
	tailor := &fakeTailor{result: domain.CV{Summary: "Tailored summary"}}

	h := tailoring.TailorCVHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{cvID: cv}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{listingID: listing}},
		Tailor:   tailor,
	}

	resp, err := h.Handle(context.Background(), tailoring.TailorCVQuery{UserID: userID, CVID: cvID, ListingID: listingID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.CV.Summary != "Tailored summary" {
		t.Fatalf("got Summary %q, want %q", resp.CV.Summary, "Tailored summary")
	}
	if tailor.gotCV.ID != cvID || tailor.gotListing.ID != listingID {
		t.Fatalf("tailor received the wrong CV/listing: %+v / %+v", tailor.gotCV, tailor.gotListing)
	}
}

func TestTailorCVHandler_CVNotOwnedByCaller_PropagatesNotFound(t *testing.T) {
	h := tailoring.TailorCVHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{}},
		Tailor:   &fakeTailor{},
	}

	_, err := h.Handle(context.Background(), tailoring.TailorCVQuery{UserID: uuid.New(), CVID: uuid.New(), ListingID: uuid.New()})
	if err != domain.ErrCVNotFound {
		t.Fatalf("got %v, want ErrCVNotFound", err)
	}
}

func TestTailorCVHandler_ListingNotFound_PropagatesError(t *testing.T) {
	cvID := uuid.New()
	h := tailoring.TailorCVHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{}},
		Tailor:   &fakeTailor{},
	}

	_, err := h.Handle(context.Background(), tailoring.TailorCVQuery{UserID: uuid.New(), CVID: cvID, ListingID: uuid.New()})
	if err != domain.ErrListingNotFound {
		t.Fatalf("got %v, want ErrListingNotFound", err)
	}
}

func TestTailorCVHandler_TailorError_Propagates(t *testing.T) {
	cvID := uuid.New()
	listingID := uuid.New()
	wantErr := domain.ErrCVNotFound // stand-in for "tailor rejected invented content"
	h := tailoring.TailorCVHandler{
		CVs:      fakeCVGetter{cvs: map[uuid.UUID]domain.CV{cvID: {ID: cvID}}},
		Listings: fakeListingGetter{listings: map[uuid.UUID]domain.Listing{listingID: {ID: listingID}}},
		Tailor:   &fakeTailor{err: wantErr},
	}

	_, err := h.Handle(context.Background(), tailoring.TailorCVQuery{UserID: uuid.New(), CVID: cvID, ListingID: listingID})
	if err != wantErr {
		t.Fatalf("got %v, want %v", err, wantErr)
	}
}
