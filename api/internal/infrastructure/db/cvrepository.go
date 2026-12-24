package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// cvLimit is 1 master + 4 supplementary CVs per user, per the spec's CV
// model decision (Round 2 Amendments).
const cvLimit = 5

// cvData is everything about a CV except its id/label/is_master, which
// live in their own columns — this is what's stored in the cvs.data jsonb
// column.
type cvData struct {
	Contact    domain.Contact           `json:"contact"`
	Summary    string                   `json:"summary"`
	Experience []domain.ExperienceEntry `json:"experience"`
	Education  []domain.EducationEntry  `json:"education"`
	Skills     []string                 `json:"skills"`
	References []domain.Reference       `json:"references"`
}

// CVRepository is the Postgres implementation of domain.CVRepository,
// backed by sqlc-generated queries. It is constructed with the pool
// produced by NewPool (production) or NewTestPool (tests) — see
// ADR-0003's amendment on schema-level isolation.
type CVRepository struct {
	q *sqlcgen.Queries
}

// NewCVRepository wraps pool in a domain.CVRepository implementation.
func NewCVRepository(pool *pgxpool.Pool) *CVRepository {
	return &CVRepository{q: sqlcgen.New(pool)}
}

var _ domain.CVRepository = (*CVRepository)(nil)

func (r *CVRepository) Create(ctx context.Context, userID uuid.UUID, cv domain.CV) (domain.CV, error) {
	count, err := r.countForUser(ctx, userID)
	if err != nil {
		return domain.CV{}, fmt.Errorf("db: count cvs: %w", err)
	}
	if count >= cvLimit {
		return domain.CV{}, domain.ErrCVLimitReached
	}

	if cv.IsMaster {
		hasMaster, err := r.hasMaster(ctx, userID)
		if err != nil {
			return domain.CV{}, fmt.Errorf("db: check existing master: %w", err)
		}
		if hasMaster {
			return domain.CV{}, domain.ErrMultipleMasterCVs
		}
	}

	data, err := json.Marshal(toCVData(cv))
	if err != nil {
		return domain.CV{}, fmt.Errorf("db: marshal cv data: %w", err)
	}

	row, err := r.q.CreateCV(ctx, sqlcgen.CreateCVParams{
		UserID:   toPgUUID(userID),
		Label:    cv.Label,
		IsMaster: cv.IsMaster,
		Data:     string(data),
	})
	if err != nil {
		return domain.CV{}, fmt.Errorf("db: create cv: %w", err)
	}
	return rowToCV(row)
}

func (r *CVRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.CV, error) {
	row, err := r.q.GetCVByID(ctx, sqlcgen.GetCVByIDParams{ID: toPgUUID(id), UserID: toPgUUID(userID)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CV{}, domain.ErrCVNotFound
		}
		return domain.CV{}, fmt.Errorf("db: get cv: %w", err)
	}
	return rowToCV(row)
}

func (r *CVRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.CV, error) {
	rows, err := r.q.ListCVsForUser(ctx, toPgUUID(userID))
	if err != nil {
		return nil, fmt.Errorf("db: list cvs: %w", err)
	}
	cvs := make([]domain.CV, 0, len(rows))
	for _, row := range rows {
		cv, err := rowToCV(row)
		if err != nil {
			return nil, err
		}
		cvs = append(cvs, cv)
	}
	return cvs, nil
}

func (r *CVRepository) UpdateLabel(ctx context.Context, userID, id uuid.UUID, label string) (domain.CV, error) {
	row, err := r.q.UpdateCVLabel(ctx, sqlcgen.UpdateCVLabelParams{ID: toPgUUID(id), UserID: toPgUUID(userID), Label: label})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CV{}, domain.ErrCVNotFound
		}
		return domain.CV{}, fmt.Errorf("db: update cv label: %w", err)
	}
	return rowToCV(row)
}

func (r *CVRepository) UpdateContent(ctx context.Context, userID, id uuid.UUID, cv domain.CV) (domain.CV, error) {
	data, err := json.Marshal(toCVData(cv))
	if err != nil {
		return domain.CV{}, fmt.Errorf("db: marshal cv data: %w", err)
	}
	row, err := r.q.UpdateCVContent(ctx, sqlcgen.UpdateCVContentParams{ID: toPgUUID(id), UserID: toPgUUID(userID), Data: string(data)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CV{}, domain.ErrCVNotFound
		}
		return domain.CV{}, fmt.Errorf("db: update cv content: %w", err)
	}
	return rowToCV(row)
}

func (r *CVRepository) Delete(ctx context.Context, userID, id uuid.UUID) error {
	affected, err := r.q.DeleteCV(ctx, sqlcgen.DeleteCVParams{ID: toPgUUID(id), UserID: toPgUUID(userID)})
	if err != nil {
		return fmt.Errorf("db: delete cv: %w", err)
	}
	if affected == 0 {
		return domain.ErrCVNotFound
	}
	return nil
}

func (r *CVRepository) countForUser(ctx context.Context, userID uuid.UUID) (int, error) {
	n, err := r.q.CountCVsForUser(ctx, toPgUUID(userID))
	return int(n), err
}

func (r *CVRepository) hasMaster(ctx context.Context, userID uuid.UUID) (bool, error) {
	return r.q.UserHasMasterCV(ctx, toPgUUID(userID))
}

func toCVData(cv domain.CV) cvData {
	return cvData{
		Contact:    cv.Contact,
		Summary:    cv.Summary,
		Experience: cv.Experience,
		Education:  cv.Education,
		Skills:     cv.Skills,
		References: cv.References,
	}
}

func rowToCV(row sqlcgen.Cv) (domain.CV, error) {
	var data cvData
	if err := json.Unmarshal([]byte(row.Data), &data); err != nil {
		return domain.CV{}, fmt.Errorf("db: unmarshal cv data: %w", err)
	}
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.CV{}, err
	}
	return domain.CV{
		ID:         id,
		Label:      row.Label,
		IsMaster:   row.IsMaster,
		Contact:    data.Contact,
		Summary:    data.Summary,
		Experience: data.Experience,
		Education:  data.Education,
		Skills:     data.Skills,
		References: data.References,
	}, nil
}

func toPgUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}

func fromPgUUID(id pgtype.UUID) (uuid.UUID, error) {
	if !id.Valid {
		return uuid.Nil, fmt.Errorf("db: null uuid")
	}
	return id.Bytes, nil
}
