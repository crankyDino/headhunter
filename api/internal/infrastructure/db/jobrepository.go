package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/db/sqlcgen"
)

// JobRepository is the Postgres implementation of domain.JobRepository —
// the async queue for scoring/tailoring (see domain/job.go).
type JobRepository struct {
	q *sqlcgen.Queries
}

func NewJobRepository(pool *pgxpool.Pool) *JobRepository {
	return &JobRepository{q: sqlcgen.New(pool)}
}

var _ domain.JobRepository = (*JobRepository)(nil)

func (r *JobRepository) Enqueue(ctx context.Context, userID uuid.UUID, jobType domain.JobType, payload []byte) (domain.Job, error) {
	row, err := r.q.EnqueueJob(ctx, sqlcgen.EnqueueJobParams{
		UserID:  toPgUUID(userID),
		Type:    sqlcgen.JobType(jobType),
		Payload: string(payload),
	})
	if err != nil {
		return domain.Job{}, fmt.Errorf("db: enqueue job: %w", err)
	}
	return rowToJob(row)
}

func (r *JobRepository) Get(ctx context.Context, userID, id uuid.UUID) (domain.Job, error) {
	row, err := r.q.GetJob(ctx, sqlcgen.GetJobParams{ID: toPgUUID(id), UserID: toPgUUID(userID)})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrJobNotFound
		}
		return domain.Job{}, fmt.Errorf("db: get job: %w", err)
	}
	return rowToJob(row)
}

func (r *JobRepository) ClaimNext(ctx context.Context) (domain.Job, error) {
	row, err := r.q.ClaimNextPendingJob(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Job{}, domain.ErrNoPendingJob
		}
		return domain.Job{}, fmt.Errorf("db: claim next job: %w", err)
	}
	return rowToJob(row)
}

func (r *JobRepository) Complete(ctx context.Context, id uuid.UUID, result []byte) error {
	if err := r.q.CompleteJob(ctx, sqlcgen.CompleteJobParams{ID: toPgUUID(id), Result: string(result)}); err != nil {
		return fmt.Errorf("db: complete job: %w", err)
	}
	return nil
}

func (r *JobRepository) Fail(ctx context.Context, id uuid.UUID, errMsg string) error {
	if err := r.q.FailJob(ctx, sqlcgen.FailJobParams{ID: toPgUUID(id), Error: pgtype.Text{String: errMsg, Valid: true}}); err != nil {
		return fmt.Errorf("db: fail job: %w", err)
	}
	return nil
}

func rowToJob(row sqlcgen.Job) (domain.Job, error) {
	id, err := fromPgUUID(row.ID)
	if err != nil {
		return domain.Job{}, err
	}
	userID, err := fromPgUUID(row.UserID)
	if err != nil {
		return domain.Job{}, err
	}
	var errMsg string
	if row.Error.Valid {
		errMsg = row.Error.String
	}
	return domain.Job{
		ID:      id,
		UserID:  userID,
		Type:    domain.JobType(row.Type),
		Status:  domain.JobStatus(row.Status),
		Payload: []byte(row.Payload),
		Result:  row.Result,
		Error:   errMsg,
	}, nil
}
