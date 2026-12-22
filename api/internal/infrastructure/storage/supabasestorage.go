// Package storage implements domain.TemplateStorage against the
// Supabase Storage REST API. It is a true edge (an external HTTP
// service) — exercised here against a fake HTTP server to prove the
// request shape, not against the real Supabase Storage endpoint.
package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// SupabaseStorageClient is the Postgres-adjacent, Storage-flavoured
// implementation of domain.TemplateStorage.
type SupabaseStorageClient struct {
	baseURL        string
	serviceRoleKey string
	bucket         string
	httpClient     *http.Client
}

func NewSupabaseStorageClient(baseURL, serviceRoleKey, bucket string) *SupabaseStorageClient {
	return &SupabaseStorageClient{
		baseURL:        baseURL,
		serviceRoleKey: serviceRoleKey,
		bucket:         bucket,
		httpClient:     &http.Client{},
	}
}

var _ domain.TemplateStorage = (*SupabaseStorageClient)(nil)

func (c *SupabaseStorageClient) objectURL(path string) string {
	return fmt.Sprintf("%s/storage/v1/object/%s/%s", c.baseURL, c.bucket, path)
}

func (c *SupabaseStorageClient) Upload(ctx context.Context, path string, contentType string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.objectURL(path), bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("storage: build upload request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.serviceRoleKey)
	req.Header.Set("Content-Type", contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("storage: upload request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("storage: upload failed with status %d: %s", resp.StatusCode, msg)
	}
	return nil
}

func (c *SupabaseStorageClient) Download(ctx context.Context, path string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.objectURL(path), nil)
	if err != nil {
		return nil, fmt.Errorf("storage: build download request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.serviceRoleKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("storage: download request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("storage: read download response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("storage: download failed with status %d: %s", resp.StatusCode, body)
	}
	return body, nil
}

func (c *SupabaseStorageClient) Delete(ctx context.Context, path string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.objectURL(path), nil)
	if err != nil {
		return fmt.Errorf("storage: build delete request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.serviceRoleKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("storage: delete request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("storage: delete failed with status %d: %s", resp.StatusCode, msg)
	}
	return nil
}
