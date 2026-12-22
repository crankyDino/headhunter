package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// UserSettingsRepository is the Postgres implementation of
// domain.UserSettingsRepository.
type UserSettingsRepository struct {
	q *sqlcgen.Queries
}

func NewUserSettingsRepository(pool *pgxpool.Pool) *UserSettingsRepository {
	return &UserSettingsRepository{q: sqlcgen.New(pool)}
}

var _ domain.UserSettingsRepository = (*UserSettingsRepository)(nil)

func (r *UserSettingsRepository) GetOrCreate(ctx context.Context, userID uuid.UUID) (domain.UserSettings, error) {
	row, err := r.q.GetOrCreateUserSettings(ctx, toPgUUID(userID))
	if err != nil {
		return domain.UserSettings{}, fmt.Errorf("db: get or create user settings: %w", err)
	}
	return rowToUserSettings(row)
}

func (r *UserSettingsRepository) SetProcessingPaused(ctx context.Context, userID uuid.UUID, paused bool) (domain.UserSettings, error) {
	row, err := r.q.SetProcessingPaused(ctx, sqlcgen.SetProcessingPausedParams{
		UserID:           toPgUUID(userID),
		ProcessingPaused: paused,
	})
	if err != nil {
		return domain.UserSettings{}, fmt.Errorf("db: set processing paused: %w", err)
	}
	return rowToUserSettings(row)
}

func rowToUserSettings(row sqlcgen.UserSetting) (domain.UserSettings, error) {
	userID, err := fromPgUUID(row.UserID)
	if err != nil {
		return domain.UserSettings{}, fmt.Errorf("db: user settings user_id: %w", err)
	}
	return domain.UserSettings{UserID: userID, ProcessingPaused: row.ProcessingPaused}, nil
}
