package feed_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeFeedStatusUpdater struct {
	gotUserID, gotFeedEntryID uuid.UUID
	gotStatus                 domain.FeedStatus
	entry                     domain.UserFeedEntry
	err                       error
}

func (f *fakeFeedStatusUpdater) UpdateStatus(ctx context.Context, userID, feedEntryID uuid.UUID, status domain.FeedStatus) (domain.UserFeedEntry, error) {
	f.gotUserID, f.gotFeedEntryID, f.gotStatus = userID, feedEntryID, status
	return f.entry, f.err
}

func TestUpdateFeedStatusHandler_PassesThroughToRepository(t *testing.T) {
	userID := uuid.New()
	feedEntryID := uuid.New()
	fake := &fakeFeedStatusUpdater{entry: domain.UserFeedEntry{ID: feedEntryID, Status: domain.FeedStatusApplied}}
	handler := feed.UpdateFeedStatusHandler{Feed: fake}

	resp, err := handler.Handle(context.Background(), feed.UpdateFeedStatusCommand{
		UserID: userID, FeedEntryID: feedEntryID, Status: domain.FeedStatusApplied,
	})
	if err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if fake.gotUserID != userID || fake.gotFeedEntryID != feedEntryID || fake.gotStatus != domain.FeedStatusApplied {
		t.Fatalf("repository called with wrong args: %+v", fake)
	}
	if resp.Entry.Status != domain.FeedStatusApplied {
		t.Fatalf("got status %q, want applied", resp.Entry.Status)
	}
}

func TestUpdateFeedStatusHandler_PropagatesNotFound(t *testing.T) {
	fake := &fakeFeedStatusUpdater{err: domain.ErrFeedEntryNotFound}
	handler := feed.UpdateFeedStatusHandler{Feed: fake}

	_, err := handler.Handle(context.Background(), feed.UpdateFeedStatusCommand{
		UserID: uuid.New(), FeedEntryID: uuid.New(), Status: domain.FeedStatusApplied,
	})
	if !errors.Is(err, domain.ErrFeedEntryNotFound) {
		t.Fatalf("got err %v, want ErrFeedEntryNotFound", err)
	}
}
