// Package agent implements domain.AlignmentScorer against Hermes's
// own OpenAI-compatible API server (BMO). This is the one and only
// place in the codebase allowed to build an LLM payload from a CV —
// see domain.AlignmentScorer's comment and AGENTS.md rule 4.
package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// HermesAgentClient is the domain.AlignmentScorer implementation that
// talks to Hermes's own OpenAI-compatible /v1/chat/completions
// endpoint (BMO).
type HermesAgentClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewHermesAgentClient(baseURL, apiKey string) *HermesAgentClient {
	return &HermesAgentClient{baseURL: baseURL, apiKey: apiKey, httpClient: &http.Client{}}
}

var _ domain.AlignmentScorer = (*HermesAgentClient)(nil)

const scoringSystemPrompt = `You score how well a candidate's CV fits a job listing. ` +
	`Respond with ONLY a single JSON object, no prose, no markdown fences, matching exactly:
{"fit_score": <integer 0-100>, "keyword_gaps": [<string>, ...], "suggested_edits": [<string>, ...]}`

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type alignmentScoreJSON struct {
	FitScore       int      `json:"fit_score"`
	KeywordGaps    []string `json:"keyword_gaps"`
	SuggestedEdits []string `json:"suggested_edits"`
}

func (c *HermesAgentClient) ScoreAlignment(ctx context.Context, cv domain.CV, listing domain.Listing) (domain.AlignmentScore, error) {
	// The LLM payload firewall: every byte of the CV that reaches the
	// prompt below comes from this stripped copy, never the original.
	safe := domain.StripForLLM(cv)
	prompt := buildScoringPrompt(safe, listing)

	reqBody, err := json.Marshal(chatCompletionRequest{
		Model: "hermes-agent",
		Messages: []chatMessage{
			{Role: "system", Content: scoringSystemPrompt},
			{Role: "user", Content: prompt},
		},
		Stream: false,
	})
	if err != nil {
		return domain.AlignmentScore{}, fmt.Errorf("agent: build request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(reqBody))
	if err != nil {
		return domain.AlignmentScore{}, fmt.Errorf("agent: build http request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.AlignmentScore{}, fmt.Errorf("agent: request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.AlignmentScore{}, fmt.Errorf("agent: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.AlignmentScore{}, fmt.Errorf("agent: non-2xx response (status %d): %s", resp.StatusCode, respBody)
	}

	var parsed chatCompletionResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return domain.AlignmentScore{}, fmt.Errorf("agent: decode chat completion response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return domain.AlignmentScore{}, fmt.Errorf("agent: chat completion response had no choices")
	}

	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	var score alignmentScoreJSON
	if err := json.Unmarshal([]byte(content), &score); err != nil {
		return domain.AlignmentScore{}, fmt.Errorf("agent: model response was not the expected JSON shape: %w (content: %s)", err, content)
	}

	return domain.AlignmentScore{
		FitScore:       score.FitScore,
		KeywordGaps:    score.KeywordGaps,
		SuggestedEdits: score.SuggestedEdits,
	}, nil
}

func buildScoringPrompt(cv domain.CV, listing domain.Listing) string {
	var b strings.Builder
	b.WriteString("Job listing:\n")
	fmt.Fprintf(&b, "Title: %s\nCompany: %s\nLocation: %s\n", listing.Title, listing.Company, listing.Location)
	fmt.Fprintf(&b, "Description: %s\n\n", listing.Description)

	b.WriteString("Candidate CV (contact details and references already removed):\n")
	fmt.Fprintf(&b, "Summary: %s\n", cv.Summary)
	b.WriteString("Skills: ")
	b.WriteString(strings.Join(cv.Skills, ", "))
	b.WriteString("\n")
	for _, e := range cv.Experience {
		fmt.Fprintf(&b, "- %s at %s: %s\n", e.Title, e.Employer, strings.Join(e.Bullets, "; "))
	}
	return b.String()
}
