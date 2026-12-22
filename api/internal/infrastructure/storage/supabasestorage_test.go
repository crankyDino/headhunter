package storage_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/infrastructure/storage"
)

func TestSupabaseStorageClient_Upload_SendsCorrectRequest(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotContentType string
	var gotBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotContentType = r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := storage.NewSupabaseStorageClient(server.URL, "test-service-role-key", "cv-templates")

	err := client.Upload(context.Background(), "user-123/template.hbs", "text/plain", []byte("hello template"))
	if err != nil {
		t.Fatalf("Upload: %v", err)
	}

	if gotMethod != http.MethodPut {
		t.Fatalf("got method %q, want PUT (idempotent overwrite)", gotMethod)
	}
	if gotPath != "/storage/v1/object/cv-templates/user-123/template.hbs" {
		t.Fatalf("got path %q, want the bucket+path composed correctly", gotPath)
	}
	if gotAuth != "Bearer test-service-role-key" {
		t.Fatalf("got Authorization %q, want the service role key as a bearer token", gotAuth)
	}
	if gotContentType != "text/plain" {
		t.Fatalf("got Content-Type %q, want it passed through", gotContentType)
	}
	if string(gotBody) != "hello template" {
		t.Fatalf("got body %q, want the uploaded bytes", gotBody)
	}
}

func TestSupabaseStorageClient_Upload_NonOKResponse_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"not authorized"}`))
	}))
	defer server.Close()

	client := storage.NewSupabaseStorageClient(server.URL, "test-service-role-key", "cv-templates")

	err := client.Upload(context.Background(), "user-123/template.hbs", "text/plain", []byte("hello"))
	if err == nil {
		t.Fatal("expected an error on a non-2xx response, got nil")
	}
}

func TestSupabaseStorageClient_Download_ReturnsBytes(t *testing.T) {
	var gotMethod, gotPath, gotAuth string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("hello template"))
	}))
	defer server.Close()

	client := storage.NewSupabaseStorageClient(server.URL, "test-service-role-key", "cv-templates")

	body, err := client.Download(context.Background(), "user-123/template.hbs")
	if err != nil {
		t.Fatalf("Download: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Fatalf("got method %q, want GET", gotMethod)
	}
	if gotPath != "/storage/v1/object/cv-templates/user-123/template.hbs" {
		t.Fatalf("got path %q", gotPath)
	}
	if gotAuth != "Bearer test-service-role-key" {
		t.Fatalf("got Authorization %q", gotAuth)
	}
	if string(body) != "hello template" {
		t.Fatalf("got body %q, want the downloaded bytes", body)
	}
}

func TestSupabaseStorageClient_Download_NonOKResponse_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := storage.NewSupabaseStorageClient(server.URL, "test-service-role-key", "cv-templates")

	if _, err := client.Download(context.Background(), "missing.hbs"); err == nil {
		t.Fatal("expected an error on a non-2xx response, got nil")
	}
}

func TestSupabaseStorageClient_Delete_SendsCorrectRequest(t *testing.T) {
	var gotMethod, gotPath, gotAuth string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := storage.NewSupabaseStorageClient(server.URL, "test-service-role-key", "cv-templates")

	err := client.Delete(context.Background(), "user-123/template.hbs")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if gotMethod != http.MethodDelete {
		t.Fatalf("got method %q, want DELETE", gotMethod)
	}
	if gotPath != "/storage/v1/object/cv-templates/user-123/template.hbs" {
		t.Fatalf("got path %q, want the bucket+path composed correctly", gotPath)
	}
	if gotAuth != "Bearer test-service-role-key" {
		t.Fatalf("got Authorization %q, want the service role key as a bearer token", gotAuth)
	}
}
