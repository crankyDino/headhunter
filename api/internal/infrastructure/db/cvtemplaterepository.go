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

// CVTemplateRepository is the Postgres implementation of
// domain.CVTemplateRepository (metadata only — the file bytes live in
// Storage, see internal/infrastructure/storage).
type CVTemplateRepository struct {
	q *sqlcgen.Queries
}

func NewCVTemplateRepository(pool *pgxpool.Pool) *CVTemplateRepository {
	return &CVTemplateRepository{q: sqlcgen.New(pool)}
}

var _ domain.CVTemplateRepository = (*CVTemplateRepository)(nil)

func (r *CVTemplateRepository) Create(ctx context.Context, userID uuid.UUID, t domain.CVTemplate) (domain.CVTemplate, error) {
	row, err := r.q.CreateCVTemplate(ctx, sqlcgen.CreateCVTemplateParams{
		UserID:       toPgUUID(userID),
		Name:         t.Name,
		TemplateType: string(t.Type),
		StoragePath:  t.StoragePath,
	})
	if err != nil {
		return domain.CVTemplate{}, fmt.Errorf("db: create cv template: %w", err)
	}
	return rowToCVTemplate(row)
}

func (r *CVTemplateRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.CVTemplate, error) {
	rows, err := r.q.ListCVTemplates(ctx, toPgUUID(userID))
	if err != nil {
		return nil, fmt.Errorf("db: list cv templates: %w", err)
	}
	templates := make([]domain.CVTemplate, 0, len(rows))
	for _, row := range rows {
		t, err := rowToCVTemplate(row)
		if err != nil {
			return nil, err
		}
		templates = append(templates, t)
	}
	return templates, nil
}

func (r *CVTemplateRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.CVTemplate, error) {
	row, err := r.q.GetCVTemplate(ctx, sqlcgen.GetCVTemplateParams{UserID: toPgUUID(userID), ID: toPgUUID(id)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CVTemplate{}, domain.ErrCVTemplateNotFound
		}
		return domain.CVTemplate{}, fmt.Errorf("db: get cv template: %w", err)
	}
	return rowToCVTemplate(row)
}

func (r *CVTemplateRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	affected, err := r.q.DeleteCVTemplate(ctx, sqlcgen.DeleteCVTemplateParams{UserID: toPgUUID(userID), ID: toPgUUID(id)})
	if err != nil {
		return fmt.Errorf("db: delete cv template: %w", err)
	}
	if affected == 0 {
		return domain.ErrCVTemplateNotFound
	}
	return nil
}

func rowToCVTemplate(row sqlcgen.CvTemplate) (domain.CVTemplate, error) {
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.CVTemplate{}, fmt.Errorf("db: cv template id: %w", err)
	}
	userID, err := fromPgUUID(row.UserID)
	if err != nil {
		return domain.CVTemplate{}, fmt.Errorf("db: cv template user_id: %w", err)
	}
	return domain.CVTemplate{
		ID:          id,
		UserID:      userID,
		Name:        row.Name,
		Type:        domain.TemplateType(row.TemplateType),
		StoragePath: row.StoragePath,
	}, nil
}
