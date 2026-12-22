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

// ConsentRepository is the Postgres implementation of
// domain.ConsentRepository.
type ConsentRepository struct {
	q *sqlcgen.Queries
}

func NewConsentRepository(pool *pgxpool.Pool) *ConsentRepository {
	return &ConsentRepository{q: sqlcgen.New(pool)}
}

var _ domain.ConsentRepository = (*ConsentRepository)(nil)

func (r *ConsentRepository) Grant(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType) (domain.Consent, error) {
	row, err := r.q.GrantConsent(ctx, sqlcgen.GrantConsentParams{
		UserID:      toPgUUID(userID),
		ConsentType: string(consentType),
	})
	if err != nil {
		return domain.Consent{}, fmt.Errorf("db: grant consent: %w", err)
	}
	return rowToConsent(row)
}

func (r *ConsentRepository) Revoke(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType) (domain.Consent, error) {
	row, err := r.q.RevokeConsent(ctx, sqlcgen.RevokeConsentParams{
		UserID:      toPgUUID(userID),
		ConsentType: string(consentType),
	})
	if err != nil {
		return domain.Consent{}, fmt.Errorf("db: revoke consent: %w", err)
	}
	return rowToConsent(row)
}

func (r *ConsentRepository) HasConsent(ctx context.Context, userID uuid.UUID, consentType domain.ConsentType) (bool, error) {
	row, err := r.q.GetConsent(ctx, sqlcgen.GetConsentParams{
		UserID:      toPgUUID(userID),
		ConsentType: string(consentType),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("db: get consent: %w", err)
	}
	return row.Granted, nil
}

func rowToConsent(row sqlcgen.Consent) (domain.Consent, error) {
	userID, err := fromPgUUID(row.UserID)
	if err != nil {
		return domain.Consent{}, fmt.Errorf("db: consent user_id: %w", err)
	}
	c := domain.Consent{
		UserID:  userID,
		Type:    domain.ConsentType(row.ConsentType),
		Granted: row.Granted,
	}
	if row.GrantedAt.Valid {
		t := row.GrantedAt.Time
		c.GrantedAt = &t
	}
	if row.RevokedAt.Valid {
		t := row.RevokedAt.Time
		c.RevokedAt = &t
	}
	return c, nil
}
