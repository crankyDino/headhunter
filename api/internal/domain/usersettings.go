package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserSettings holds per-user preferences. ProcessingPaused is the
// spec's objection/restriction right (GDPR Art. 21, POPIA s71): pause
// all processing (scoring, email, auto-apply) without deleting the
// account.
type UserSettings struct {
	UserID           uuid.UUID
	ProcessingPaused bool
}

// UserSettingsRepository is the seam infrastructure implements. GetOrCreate
// is idempotent: a user who never explicitly set a preference gets the
// default row (ProcessingPaused=false) created on first access rather
// than requiring a separate "initialize settings" step.
type UserSettingsRepository interface {
	GetOrCreate(ctx context.Context, userID uuid.UUID) (UserSettings, error)
	SetProcessingPaused(ctx context.Context, userID uuid.UUID, paused bool) (UserSettings, error)
}
