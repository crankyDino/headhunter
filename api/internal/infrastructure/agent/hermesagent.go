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

const tailoringSystemPrompt = `You tailor a candidate's CV to better fit a specific job listing. ` +
	`You may reorder or omit entries, reorder skills, and reword summary/bullet text for emphasis and clarity. ` +
	`You must NEVER invent or alter facts: never add an employer, job title, degree, institution, or skill that ` +
	`is not already present in the candidate's CV below, and never change a start/end date. ` +
	`Respond with ONLY a single JSON object, no prose, no markdown fences, matching exactly:
{"summary": <string>, "skills": [<string>, ...], "experience": [{"employer": <string>, "title": <string>, "start_date": <string>, "end_date": <string>, "bullets": [<string>, ...]}, ...]}`

type tailoredExperienceJSON struct {
	Employer  string   `json:"employer"`
	Title     string   `json:"title"`
	StartDate string   `json:"start_date"`
	EndDate   string   `json:"end_date"`
	Bullets   []string `json:"bullets"`
}

type tailoredCVJSON struct {
	Summary    string                   `json:"summary"`
	Skills     []string                 `json:"skills"`
	Experience []tailoredExperienceJSON `json:"experience"`
}

var _ domain.CVTailor = (*HermesAgentClient)(nil)

func (c *HermesAgentClient) TailorCV(ctx context.Context, cv domain.CV, listing domain.Listing) (domain.CV, error) {
	// The LLM payload firewall, same as ScoreAlignment: only the
	// stripped copy ever reaches the prompt.
	safe := domain.StripForLLM(cv)
	prompt := buildTailoringPrompt(safe, listing)

	reqBody, err := json.Marshal(chatCompletionRequest{
		Model: "hermes-agent",
		Messages: []chatMessage{
			{Role: "system", Content: tailoringSystemPrompt},
			{Role: "user", Content: prompt},
		},
		Stream: false,
	})
	if err != nil {
		return domain.CV{}, fmt.Errorf("agent: build request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(reqBody))
	if err != nil {
		return domain.CV{}, fmt.Errorf("agent: build http request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return domain.CV{}, fmt.Errorf("agent: request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.CV{}, fmt.Errorf("agent: read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return domain.CV{}, fmt.Errorf("agent: non-2xx response (status %d): %s", resp.StatusCode, respBody)
	}

	var parsed chatCompletionResponse
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return domain.CV{}, fmt.Errorf("agent: decode chat completion response: %w", err)
	}
	if len(parsed.Choices) == 0 {
		return domain.CV{}, fmt.Errorf("agent: chat completion response had no choices")
	}

	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	var tailored tailoredCVJSON
	if err := json.Unmarshal([]byte(content), &tailored); err != nil {
		return domain.CV{}, fmt.Errorf("agent: model response was not the expected JSON shape: %w (content: %s)", err, content)
	}

	// Reassemble into a full domain.CV. Contact and References are
	// never model output — they pass through from the ORIGINAL,
	// unstripped CV unchanged, since the model never saw them at all.
	result := domain.CV{
		Label:      cv.Label,
		IsMaster:   cv.IsMaster,
		Contact:    cv.Contact,
		Summary:    tailored.Summary,
		Skills:     tailored.Skills,
		References: cv.References,
	}
	for _, e := range tailored.Experience {
		result.Experience = append(result.Experience, domain.ExperienceEntry{
			Employer:  e.Employer,
			Title:     e.Title,
			StartDate: e.StartDate,
			EndDate:   e.EndDate,
			Bullets:   e.Bullets,
		})
	}
	// Education isn't part of the tailoring prompt (nothing to
	// reword there) — it passes straight through unchanged.
	result.Education = cv.Education

	// The safety net: never trust the model's "don't invent" promise
	// unchecked. Reject rather than pass through if it invented
	// anything structural.
	if err := domain.ValidateTailoredCV(cv, result); err != nil {
		return domain.CV{}, fmt.Errorf("agent: tailored CV failed validation, rejecting rather than returning invented content: %w", err)
	}

	return result, nil
}

func buildTailoringPrompt(cv domain.CV, listing domain.Listing) string {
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
		fmt.Fprintf(&b, "- %s at %s (%s-%s): %s\n", e.Title, e.Employer, e.StartDate, e.EndDate, strings.Join(e.Bullets, "; "))
	}
	return b.String()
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
