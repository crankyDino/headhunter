package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	appfeed "github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/domain"
	httpapi "github.com/crankyDino/headhunter/api/internal/interfaces/http"
	"github.com/crankyDino/headhunter/api/internal/platform/mediator"
)

func TestGetFeed_FullFlow_OwnerSeesItsOwnFeed(t *testing.T) {
	userID := uuid.New()
	spRepo := newFakeSearchProfileRepository()
	profile, err := spRepo.Create(context.Background(), userID, domain.SearchProfile{Name: "Mine"})
	if err != nil {
		t.Fatalf("seed profile: %v", err)
	}

	listing := domain.Listing{ID: uuid.New(), Title: "Senior Go Engineer"}
	feedRepo := &fakeFeedRepository{
		itemsByProfile: map[uuid.UUID][]domain.FeedItem{
			profile.ID: {{Listing: listing, SalaryFlagged: true}},
		},
	}

	m := mediator.New()
	mediator.Register[appfeed.GetFeedQuery, appfeed.GetFeedResponse](m, appfeed.GetFeedHandler{Profiles: spRepo, Feed: feedRepo})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userID})

	req := httptest.NewRequest(http.MethodGet, "/search-profiles/"+profile.ID.String()+"/feed", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("got status %d, want %d, body %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var body struct {
		Items []domain.FeedItem `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Items) != 1 || body.Items[0].Listing.Title != "Senior Go Engineer" || !body.Items[0].SalaryFlagged {
		t.Fatalf("got %+v", body.Items)
	}
}

func TestGetFeed_AnotherUsersProfile_Returns404(t *testing.T) {
	userA, userB := uuid.New(), uuid.New()
	spRepo := newFakeSearchProfileRepository()
	profile, err := spRepo.Create(context.Background(), userA, domain.SearchProfile{Name: "A's profile"})
	if err != nil {
		t.Fatalf("seed profile: %v", err)
	}
	feedRepo := &fakeFeedRepository{itemsByProfile: map[uuid.UUID][]domain.FeedItem{}}

	m := mediator.New()
	mediator.Register[appfeed.GetFeedQuery, appfeed.GetFeedResponse](m, appfeed.GetFeedHandler{Profiles: spRepo, Feed: feedRepo})
	router := httpapi.NewRouter(m, fakeVerifier{userID: userB})

	req := httptest.NewRequest(http.MethodGet, "/search-profiles/"+profile.ID.String()+"/feed", nil)
	req.Header.Set("Authorization", "Bearer token")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want %d — user B must not see user A's feed", rec.Code, http.StatusNotFound)
	}
}

// fakeFeedRepository is a minimal domain.UserFeedRepository stand-in for
// the HTTP wiring test — only ListForProfile matters here.
type fakeFeedRepository struct {
	itemsByProfile map[uuid.UUID][]domain.FeedItem
}

func (f *fakeFeedRepository) Upsert(context.Context, domain.UserFeedEntry) (domain.UserFeedEntry, error) {
	panic("not used by this test")
}

func (f *fakeFeedRepository) ListForProfile(_ context.Context, _ uuid.UUID, searchProfileID uuid.UUID) ([]domain.FeedItem, error) {
	return f.itemsByProfile[searchProfileID], nil
}
