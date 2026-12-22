package agent_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/agent"
)

func sampleCV() domain.CV {
	return domain.CV{
		Label:    "Master",
		IsMaster: true,
		Contact: domain.Contact{
			Name: "Ashley Example", Email: "ashley@example.invalid", Phone: "+27821234567", Address: "123 Main St",
		},
		Summary: "Backend engineer with 8 years of Go experience.",
		Experience: []domain.ExperienceEntry{
			{Employer: "Acme Corp", Title: "Senior Go Engineer", Bullets: []string{"Built the payments service"}},
		},
		Skills: []string{"Go", "Postgres", "Kubernetes"},
		References: []domain.Reference{
			{Name: "Jane Referee", Relationship: "Manager", Contact: "jane@example.invalid"},
		},
	}
}

func sampleListing() domain.Listing {
	return domain.Listing{
		Title: "Staff Go Engineer", Company: "Globex", Location: "Remote",
		Description: "We need someone deep in Go, Postgres and Kubernetes.",
	}
}

func chatCompletionResponse(content string) string {
	body, _ := json.Marshal(map[string]any{
		"id": "chatcmpl-test", "object": "chat.completion",
		"choices": []map[string]any{
			{"index": 0, "message": map[string]string{"role": "assistant", "content": content}, "finish_reason": "stop"},
		},
	})
	return string(body)
}

func TestHermesAgentClient_ScoreAlignment_ParsesResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(chatCompletionResponse(`{"fit_score": 82, "keyword_gaps": ["GraphQL"], "suggested_edits": ["Mention Kubernetes experience earlier"]}`)))
	}))
	defer server.Close()

	client := agent.NewHermesAgentClient(server.URL, "test-key")
	score, err := client.ScoreAlignment(context.Background(), sampleCV(), sampleListing())
	if err != nil {
		t.Fatalf("ScoreAlignment: %v", err)
	}
	if score.FitScore != 82 {
		t.Fatalf("got FitScore %d, want 82", score.FitScore)
	}
	if len(score.KeywordGaps) != 1 || score.KeywordGaps[0] != "GraphQL" {
		t.Fatalf("got KeywordGaps %+v", score.KeywordGaps)
	}
	if len(score.SuggestedEdits) != 1 {
		t.Fatalf("got SuggestedEdits %+v", score.SuggestedEdits)
	}
}

func TestHermesAgentClient_ScoreAlignment_StripsPIIBeforeSending(t *testing.T) {
	var gotRequestBody []byte
	var gotAuth string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotRequestBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(chatCompletionResponse(`{"fit_score": 50, "keyword_gaps": [], "suggested_edits": []}`)))
	}))
	defer server.Close()

	client := agent.NewHermesAgentClient(server.URL, "test-key")
	if _, err := client.ScoreAlignment(context.Background(), sampleCV(), sampleListing()); err != nil {
		t.Fatalf("ScoreAlignment: %v", err)
	}

	if gotAuth != "Bearer test-key" {
		t.Fatalf("got Authorization %q, want the API key as a bearer token", gotAuth)
	}

	body := string(gotRequestBody)
	// This is the test that matters: the LLM payload firewall. None of
	// the CV's contact details or third-party reference contact may
	// ever reach the request body, regardless of what the prompt
	// construction code does internally.
	forbidden := []string{"ashley@example.invalid", "+27821234567", "123 Main St", "jane@example.invalid", "Ashley Example", "Jane Referee"}
	for _, f := range forbidden {
		if strings.Contains(body, f) {
			t.Fatalf("request body contains %q — PII leaked into the LLM payload, firewall failed", f)
		}
	}
	// Sanity: the non-PII content (skills, summary) should still be
	// present, proving this isn't a false pass from an empty body.
	if !strings.Contains(body, "Go") {
		t.Fatal("request body is missing expected non-PII content — test fixture or request building is broken")
	}
}

func TestHermesAgentClient_ScoreAlignment_MalformedJSON_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(chatCompletionResponse(`not valid json`)))
	}))
	defer server.Close()

	client := agent.NewHermesAgentClient(server.URL, "test-key")
	_, err := client.ScoreAlignment(context.Background(), sampleCV(), sampleListing())
	if err == nil {
		t.Fatal("expected an error for a malformed model response, got nil")
	}
}

func TestHermesAgentClient_ScoreAlignment_NonOKResponse_ReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := agent.NewHermesAgentClient(server.URL, "wrong-key")
	_, err := client.ScoreAlignment(context.Background(), sampleCV(), sampleListing())
	if err == nil {
		t.Fatal("expected an error for a non-2xx response, got nil")
	}
}
