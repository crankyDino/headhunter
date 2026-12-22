package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ConsentType identifies what a consent record is for. v1 has exactly
// one: auto-apply isn't built yet (deferred to v1.1), but the consent
// mechanism exists now so "consent re-checked at submit time" (the
// spec's non-negotiable) has something real to check once it is.
type ConsentType string

const ConsentTypeAutoApply ConsentType = "auto_apply"

type Consent struct {
	UserID    uuid.UUID
	Type      ConsentType
	Granted   bool
	GrantedAt *time.Time
	RevokedAt *time.Time
}

// ConsentRepository is the seam infrastructure implements. Grant/Revoke
// upsert per (user, type) — a user can change their mind any number of
// times, this isn't an append-only log of every toggle.
type ConsentRepository interface {
	Grant(ctx context.Context, userID uuid.UUID, consentType ConsentType) (Consent, error)
	Revoke(ctx context.Context, userID uuid.UUID, consentType ConsentType) (Consent, error)
	// HasConsent is what every consent-gated action (auto-apply, once
	// built) must call at submit time — never cache this across a
	// request. Returns false, not an error, when no record exists yet.
	HasConsent(ctx context.Context, userID uuid.UUID, consentType ConsentType) (bool, error)
}
