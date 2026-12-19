package domain

import (
	"context"

	"github.com/google/uuid"
)

// TokenVerifier validates a bearer token and returns the authenticated
// user's ID. Infrastructure provides the concrete implementation (HS256
// shared-secret today, swappable to Supabase's JWKS later — see
// ADR-0002's "swappable adapter" pattern); interfaces/http depends only on
// this interface, never on the concrete type, so depguard's
// interfaces-no-direct-infra rule holds.
type TokenVerifier interface {
	VerifyUserID(ctx context.Context, token string) (uuid.UUID, error)
}
