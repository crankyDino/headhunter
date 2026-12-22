// Package cvtemplate holds the CV template upload/list/delete use
// cases. The actual file bytes go to Storage (a true edge); this
// package only ever talks to the narrow storagePutter/storageDeleter
// and repository interfaces, never the concrete Supabase client.
package cvtemplate

import (
	"context"

	"github.com/google/uuid"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

type storagePutter interface {
	Upload(ctx context.Context, path, contentType string, body []byte) error
}

type storageDeleter interface {
	Delete(ctx context.Context, path string) error
}

type templateRepo interface {
	Create(ctx context.Context, userID uuid.UUID, t domain.CVTemplate) (domain.CVTemplate, error)
	List(ctx context.Context, userID uuid.UUID) ([]domain.CVTemplate, error)
	Get(ctx context.Context, userID, id uuid.UUID) (domain.CVTemplate, error)
	Delete(ctx context.Context, userID, id uuid.UUID) error
}

type UploadCommand struct {
	UserID      uuid.UUID
	Name        string
	Type        domain.TemplateType
	ContentType string
	Body        []byte
}

type TemplateResponse struct {
	Template domain.CVTemplate
}

// UploadHandler uploads the file bytes to Storage first, then records
// metadata only on a successful upload — never the other way around,
// so a metadata row is never created pointing at a file that doesn't
// exist.
type UploadHandler struct {
	Storage storagePutter
	Repo    templateRepo
}

func (h UploadHandler) Handle(ctx context.Context, cmd UploadCommand) (TemplateResponse, error) {
	path := cmd.UserID.String() + "/" + uuid.NewString()

	if err := h.Storage.Upload(ctx, path, cmd.ContentType, cmd.Body); err != nil {
		return TemplateResponse{}, err
	}

	created, err := h.Repo.Create(ctx, cmd.UserID, domain.CVTemplate{
		Name:        cmd.Name,
		Type:        cmd.Type,
		StoragePath: path,
	})
	if err != nil {
		return TemplateResponse{}, err
	}
	return TemplateResponse{Template: created}, nil
}

type ListQuery struct {
	UserID uuid.UUID
}

type ListResponse struct {
	Templates []domain.CVTemplate
}

type ListHandler struct {
	Repo templateRepo
}

func (h ListHandler) Handle(ctx context.Context, q ListQuery) (ListResponse, error) {
	templates, err := h.Repo.List(ctx, q.UserID)
	if err != nil {
		return ListResponse{}, err
	}
	return ListResponse{Templates: templates}, nil
}

type DeleteCommand struct {
	UserID uuid.UUID
	ID     uuid.UUID
}

type DeleteResponse struct{}

// DeleteHandler deletes the metadata row first — if that fails
// (wrong owner, doesn't exist), the Storage object is never touched.
// Only on a confirmed metadata delete does the Storage object get
// removed. This order matters: it's what stops a rejected cross-user
// delete attempt from being able to destroy the real owner's file.
type DeleteHandler struct {
	Repo    templateRepo
	Storage storageDeleter
}

func (h DeleteHandler) Handle(ctx context.Context, cmd DeleteCommand) (DeleteResponse, error) {
	template, err := h.Repo.Get(ctx, cmd.UserID, cmd.ID)
	if err != nil {
		return DeleteResponse{}, err
	}
	if err := h.Repo.Delete(ctx, cmd.UserID, cmd.ID); err != nil {
		return DeleteResponse{}, err
	}
	if err := h.Storage.Delete(ctx, template.StoragePath); err != nil {
		return DeleteResponse{}, err
	}
	return DeleteResponse{}, nil
}
