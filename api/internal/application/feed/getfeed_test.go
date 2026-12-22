package feed_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeProfileOwnershipChecker struct {
	err error
}

func (f fakeProfileOwnershipChecker) Get(context.Context, uuid.UUID, uuid.UUID) (domain.SearchProfile, error) {
	return domain.SearchProfile{}, f.err
}

type fakeFeedReader struct {
	items []domain.FeedItem
}

func (f fakeFeedReader) ListForProfile(context.Context, uuid.UUID, uuid.UUID) ([]domain.FeedItem, error) {
	return f.items, nil
}

func TestGetFeedHandler_ReturnsItemsWhenProfileIsOwnedByCaller(t *testing.T) {
	items := []domain.FeedItem{{Listing: domain.Listing{Title: "Role"}, SalaryFlagged: true}}
	h := feed.GetFeedHandler{Profiles: fakeProfileOwnershipChecker{}, Feed: fakeFeedReader{items: items}}

	resp, err := h.Handle(context.Background(), feed.GetFeedQuery{UserID: uuid.New(), SearchProfileID: uuid.New()})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Items) != 1 || resp.Items[0].Listing.Title != "Role" {
		t.Fatalf("got %+v, want the one item passed through", resp.Items)
	}
}

func TestGetFeedHandler_ProfileNotOwned_PropagatesErrSearchProfileNotFound(t *testing.T) {
	h := feed.GetFeedHandler{
		Profiles: fakeProfileOwnershipChecker{err: domain.ErrSearchProfileNotFound},
		Feed:     fakeFeedReader{},
	}

	_, err := h.Handle(context.Background(), feed.GetFeedQuery{UserID: uuid.New(), SearchProfileID: uuid.New()})
	if !errors.Is(err, domain.ErrSearchProfileNotFound) {
		t.Fatalf("got %v, want domain.ErrSearchProfileNotFound (never reach the feed for an unowned profile)", err)
	}
}
