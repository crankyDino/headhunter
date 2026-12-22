package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type consentGranter interface {
	Grant(ctx context.Context, userID uuid.UUID, t domain.ConsentType) (domain.Consent, error)
}

type consentRevoker interface {
	Revoke(ctx context.Context, userID uuid.UUID, t domain.ConsentType) (domain.Consent, error)
}

// GrantConsentCommand and RevokeConsentCommand are deliberately
// distinct types, not one ConsentCommand shared by both handlers — the
// mediator keys registration by request type, so two handlers sharing
// one command type would silently overwrite each other.
type GrantConsentCommand struct {
	UserID uuid.UUID
	Type   domain.ConsentType
}

type RevokeConsentCommand struct {
	UserID uuid.UUID
	Type   domain.ConsentType
}

type ConsentResponse struct {
	Consent domain.Consent
}

// GrantConsentHandler and RevokeConsentHandler are separate, explicit
// consent per purpose (e.g. auto-apply, once built) — distinct from
// the general ToS-based lawful basis for CVs/preferences.
type GrantConsentHandler struct {
	Repo consentGranter
}

func (h GrantConsentHandler) Handle(ctx context.Context, cmd GrantConsentCommand) (ConsentResponse, error) {
	consent, err := h.Repo.Grant(ctx, cmd.UserID, cmd.Type)
	if err != nil {
		return ConsentResponse{}, err
	}
	return ConsentResponse{Consent: consent}, nil
}

type RevokeConsentHandler struct {
	Repo consentRevoker
}

func (h RevokeConsentHandler) Handle(ctx context.Context, cmd RevokeConsentCommand) (ConsentResponse, error) {
	consent, err := h.Repo.Revoke(ctx, cmd.UserID, cmd.Type)
	if err != nil {
		return ConsentResponse{}, err
	}
	return ConsentResponse{Consent: consent}, nil
}
