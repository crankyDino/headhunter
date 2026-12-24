package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// UserFeedRepository is the Postgres implementation of
// domain.UserFeedRepository.
type UserFeedRepository struct {
	q *sqlcgen.Queries
}

func NewUserFeedRepository(pool *pgxpool.Pool) *UserFeedRepository {
	return &UserFeedRepository{q: sqlcgen.New(pool)}
}

var _ domain.UserFeedRepository = (*UserFeedRepository)(nil)

func (r *UserFeedRepository) Upsert(ctx context.Context, entry domain.UserFeedEntry) (domain.UserFeedEntry, error) {
	row, err := r.q.UpsertUserFeedEntry(ctx, sqlcgen.UpsertUserFeedEntryParams{
		UserID:          toPgUUID(entry.UserID),
		SearchProfileID: toPgUUID(entry.SearchProfileID),
		ListingID:       toPgUUID(entry.ListingID),
		SalaryFlagged:   entry.SalaryFlagged,
	})
	if err != nil {
		return domain.UserFeedEntry{}, fmt.Errorf("db: upsert user feed entry: %w", err)
	}
	return rowToUserFeedEntry(row)
}

func (r *UserFeedRepository) UpdateStatus(ctx context.Context, userID, feedEntryID uuid.UUID, status domain.FeedStatus) (domain.UserFeedEntry, error) {
	row, err := r.q.UpdateUserFeedStatus(ctx, sqlcgen.UpdateUserFeedStatusParams{
		ID:     toPgUUID(feedEntryID),
		UserID: toPgUUID(userID),
		Status: sqlcgen.FeedStatus(status),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.UserFeedEntry{}, domain.ErrFeedEntryNotFound
		}
		return domain.UserFeedEntry{}, fmt.Errorf("db: update user feed status: %w", err)
	}
	return rowToUserFeedEntry(row)
}

func rowToUserFeedEntry(row sqlcgen.UserFeed) (domain.UserFeedEntry, error) {
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.UserFeedEntry{}, err
	}
	userID, err := fromPgUUID(row.UserID)
	if err != nil {
		return domain.UserFeedEntry{}, err
	}
	profileID, err := fromPgUUID(row.SearchProfileID)
	if err != nil {
		return domain.UserFeedEntry{}, err
	}
	listingID, err := fromPgUUID(row.ListingID)
	if err != nil {
		return domain.UserFeedEntry{}, err
	}
	return domain.UserFeedEntry{
		ID:              id,
		UserID:          userID,
		SearchProfileID: profileID,
		ListingID:       listingID,
		SalaryFlagged:   row.SalaryFlagged,
		Status:          domain.FeedStatus(row.Status),
	}, nil
}

func (r *UserFeedRepository) ListForProfile(ctx context.Context, userID, searchProfileID uuid.UUID) ([]domain.FeedItem, error) {
	rows, err := r.q.ListFeedForProfile(ctx, sqlcgen.ListFeedForProfileParams{
		UserID:          toPgUUID(userID),
		SearchProfileID: toPgUUID(searchProfileID),
	})
	if err != nil {
		return nil, fmt.Errorf("db: list feed for profile: %w", err)
	}

	items := make([]domain.FeedItem, 0, len(rows))
	for _, row := range rows {
		listing, err := rowToListing(listingFields{
			ID:             row.ID,
			Source:         row.Source,
			ExternalID:     row.ExternalID,
			JobKey:         row.JobKey,
			Title:          row.Title,
			Company:        row.Company,
			Location:       row.Location,
			RemoteType:     row.RemoteType,
			Description:    row.Description,
			SalaryMin:      row.SalaryMin,
			SalaryMax:      row.SalaryMax,
			ClosingDate:    row.ClosingDate,
			PostedAt:       row.PostedAt,
			Url:            row.Url,
			IntegrityFlags: row.IntegrityFlags,
			RoleSlugs:      row.RoleSlugs,
		})
		if err != nil {
			return nil, err
		}
		feedEntryID, err := fromPgUUID(row.FeedEntryID)
		if err != nil {
			return nil, err
		}
		items = append(items, domain.FeedItem{
			FeedEntryID:   feedEntryID,
			Listing:       listing,
			SalaryFlagged: row.SalaryFlagged,
			Status:        domain.FeedStatus(row.Status),
		})
	}
	return items, nil
}
