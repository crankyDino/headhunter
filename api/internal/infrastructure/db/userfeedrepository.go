package db

import (
	"context"
	"fmt"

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
	}, nil
}
