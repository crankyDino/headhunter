package domain

import (
	"context"

	"github.com/google/uuid"
)

// AccountRepository is the seam infrastructure implements for
// account-level operations that don't belong to any single
// user-owned table.
type AccountRepository interface {
	// DeleteAccount hard-deletes the auth.users row for userID. Every
	// user-owned table (cvs, search_profiles, user_feed, ...) has an
	// "on delete cascade" foreign key to auth.users, so this is a real
	// hard delete across the whole account, not a soft-delete flag — see
	// the spec's erasure right (GDPR Art. 17, POPIA s24). Idempotent:
	// deleting an already-deleted or nonexistent account is not an
	// error.
	DeleteAccount(ctx context.Context, userID uuid.UUID) error
}
