package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type userSettingsRepo interface {
	GetOrCreate(ctx context.Context, userID uuid.UUID) (domain.UserSettings, error)
	SetProcessingPaused(ctx context.Context, userID uuid.UUID, paused bool) (domain.UserSettings, error)
}

type GetSettingsQuery struct {
	UserID uuid.UUID
}

type SettingsResponse struct {
	Settings domain.UserSettings
}

type GetSettingsHandler struct {
	Repo userSettingsRepo
}

func (h GetSettingsHandler) Handle(ctx context.Context, q GetSettingsQuery) (SettingsResponse, error) {
	settings, err := h.Repo.GetOrCreate(ctx, q.UserID)
	if err != nil {
		return SettingsResponse{}, err
	}
	return SettingsResponse{Settings: settings}, nil
}

type UpdateSettingsCommand struct {
	UserID           uuid.UUID
	ProcessingPaused bool
}

// UpdateSettingsHandler is the spec's objection/restriction right
// (GDPR Art. 21, POPIA s71) made concrete: toggling ProcessingPaused
// stops the user's profiles being matched by the feed-population job
// (see application/feed.PopulateFeedsHandler), without touching their
// data.
type UpdateSettingsHandler struct {
	Repo userSettingsRepo
}

func (h UpdateSettingsHandler) Handle(ctx context.Context, cmd UpdateSettingsCommand) (SettingsResponse, error) {
	settings, err := h.Repo.SetProcessingPaused(ctx, cmd.UserID, cmd.ProcessingPaused)
	if err != nil {
		return SettingsResponse{}, err
	}
	return SettingsResponse{Settings: settings}, nil
}
