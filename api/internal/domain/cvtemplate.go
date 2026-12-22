package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type TemplateType string

const (
	TemplateTypeHandlebars TemplateType = "handlebars"
	TemplateTypePlainText  TemplateType = "plain_text"
)

// CVTemplate is the metadata row — the file itself lives in Storage at
// StoragePath, this is just the pointer + user-facing fields.
type CVTemplate struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Type        TemplateType
	StoragePath string
}

var ErrCVTemplateNotFound = errors.New("cv template not found")

// CVTemplateRepository is the seam infrastructure implements for the
// metadata table. Like every other repository, userID is explicit on
// every method (ADR-0003/AGENTS.md rule 3) — "not found" and
// "belongs to someone else" return the same ErrCVTemplateNotFound, no
// existence leak.
type CVTemplateRepository interface {
	Create(ctx context.Context, userID uuid.UUID, t CVTemplate) (CVTemplate, error)
	List(ctx context.Context, userID uuid.UUID) ([]CVTemplate, error)
	Get(ctx context.Context, userID, id uuid.UUID) (CVTemplate, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

// TemplateStorage is the seam for the actual file bytes — a true edge
// (an external HTTP API, Supabase Storage), mocked in tests rather
// than hit for real, same as the LLM/job-site adapters.
type TemplateStorage interface {
	Upload(ctx context.Context, path string, contentType string, body []byte) error
	Delete(ctx context.Context, path string) error
	// Download fetches the raw template bytes — used when rendering a
	// CV, which needs the actual template content, not just its
	// metadata row.
	Download(ctx context.Context, path string) ([]byte, error)
}
