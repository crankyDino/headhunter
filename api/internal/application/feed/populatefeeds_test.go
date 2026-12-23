package feed_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/application/feed"
	"github.com/crankyDino/headhunter/api/internal/domain"
)

type fakeSearchProfileListing struct {
	profiles []domain.OwnedSearchProfile
}

func (f fakeSearchProfileListing) ListAll(context.Context) ([]domain.OwnedSearchProfile, error) {
	return f.profiles, nil
}

type fakeListingLister struct {
	listings []domain.Listing
}

func (f fakeListingLister) List(context.Context) ([]domain.Listing, error) {
	return f.listings, nil
}

type fakeUserFeedWriter struct {
	upserted []domain.UserFeedEntry
}

func (f *fakeUserFeedWriter) Upsert(_ context.Context, e domain.UserFeedEntry) (domain.UserFeedEntry, error) {
	f.upserted = append(f.upserted, e)
	return e, nil
}

func (f *fakeUserFeedWriter) ListForProfile(context.Context, uuid.UUID, uuid.UUID) ([]domain.FeedItem, error) {
	panic("not used by these tests")
}

func (f *fakeUserFeedWriter) UpdateStatus(context.Context, uuid.UUID, uuid.UUID, domain.FeedStatus) (domain.UserFeedEntry, error) {
	panic("not used by these tests")
}

type fakeUserSettingsLister struct {
	pausedUsers map[uuid.UUID]bool
}

func (f fakeUserSettingsLister) GetOrCreate(_ context.Context, userID uuid.UUID) (domain.UserSettings, error) {
	return domain.UserSettings{UserID: userID, ProcessingPaused: f.pausedUsers[userID]}, nil
}

func TestPopulateFeedsHandler_WritesOnlyMatchingEntries(t *testing.T) {
	userID := uuid.New()
	profileID := uuid.New()
	matchingListing := uuid.New()
	nonMatchingListing := uuid.New()

	profiles := fakeSearchProfileListing{profiles: []domain.OwnedSearchProfile{
		{UserID: userID, Profile: domain.SearchProfile{ID: profileID, RoleSlugs: []string{"backend-engineer"}}},
	}}
	listings := fakeListingLister{listings: []domain.Listing{
		{ID: matchingListing, RoleSlugs: []string{"backend-engineer"}},
		{ID: nonMatchingListing, RoleSlugs: []string{"data-scientist"}},
	}}
	writer := &fakeUserFeedWriter{}
	settings := fakeUserSettingsLister{pausedUsers: map[uuid.UUID]bool{}}

	h := feed.PopulateFeedsHandler{Profiles: profiles, Listings: listings, Feed: writer, Settings: settings}

	resp, err := h.Handle(context.Background(), feed.PopulateFeedsCommand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Written != 1 {
		t.Fatalf("got Written=%d, want 1 (only the matching listing)", resp.Written)
	}
	if len(writer.upserted) != 1 {
		t.Fatalf("got %d upserted entries, want 1", len(writer.upserted))
	}
	entry := writer.upserted[0]
	if entry.UserID != userID || entry.SearchProfileID != profileID || entry.ListingID != matchingListing {
		t.Fatalf("got %+v, want entry for the matching listing only", entry)
	}
}

func TestPopulateFeedsHandler_SetsSalaryFlagged(t *testing.T) {
	userID := uuid.New()
	profileID := uuid.New()
	listingID := uuid.New()
	minSalary := 50000

	profiles := fakeSearchProfileListing{profiles: []domain.OwnedSearchProfile{
		{UserID: userID, Profile: domain.SearchProfile{ID: profileID, MinSalary: &minSalary}},
	}}
	listings := fakeListingLister{listings: []domain.Listing{
		{ID: listingID}, // no salary stated
	}}
	writer := &fakeUserFeedWriter{}
	settings := fakeUserSettingsLister{pausedUsers: map[uuid.UUID]bool{}}

	h := feed.PopulateFeedsHandler{Profiles: profiles, Listings: listings, Feed: writer, Settings: settings}

	resp, err := h.Handle(context.Background(), feed.PopulateFeedsCommand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Written != 1 {
		t.Fatalf("got Written=%d, want 1 — a listing with no salary is flagged, not excluded", resp.Written)
	}
	if !writer.upserted[0].SalaryFlagged {
		t.Fatal("expected SalaryFlagged to be true")
	}
}

func TestPopulateFeedsHandler_SkipsPausedUsers(t *testing.T) {
	pausedUser := uuid.New()
	activeUser := uuid.New()
	pausedProfileID := uuid.New()
	activeProfileID := uuid.New()
	listingID := uuid.New()

	profiles := fakeSearchProfileListing{profiles: []domain.OwnedSearchProfile{
		{UserID: pausedUser, Profile: domain.SearchProfile{ID: pausedProfileID}},
		{UserID: activeUser, Profile: domain.SearchProfile{ID: activeProfileID}},
	}}
	listings := fakeListingLister{listings: []domain.Listing{{ID: listingID}}}
	writer := &fakeUserFeedWriter{}
	settings := fakeUserSettingsLister{pausedUsers: map[uuid.UUID]bool{pausedUser: true}}

	h := feed.PopulateFeedsHandler{Profiles: profiles, Listings: listings, Feed: writer, Settings: settings}

	resp, err := h.Handle(context.Background(), feed.PopulateFeedsCommand{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Written != 1 {
		t.Fatalf("got Written=%d, want 1 — only the active user's match, the paused user's must be skipped", resp.Written)
	}
	if writer.upserted[0].UserID != activeUser {
		t.Fatalf("got entry for user %v, want the active user %v (paused user must never be written)", writer.upserted[0].UserID, activeUser)
	}
}
