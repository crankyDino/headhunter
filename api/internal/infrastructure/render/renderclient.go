// Package render implements domain.DocumentRenderer by shelling out
// to the Bun worker at workers/cv-render/src/cli.ts. This is the
// Go-side half of the stdin-JSON/exit-code contract documented in
// that worker's README — change both together.
package render

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/crankyDino/headhunter/api/internal/domain"
)

// Client is the domain.DocumentRenderer implementation.
type Client struct {
	bunPath      string
	cliPath      string
	chromiumPath string
}

// NewClient wires the paths this adapter needs. chromiumPath is
// passed to the worker as CHROMIUM_PATH — see
// workers/cv-render/README.md for how it was sourced on this host.
func NewClient(bunPath, cliPath, chromiumPath string) *Client {
	return &Client{bunPath: bunPath, cliPath: cliPath, chromiumPath: chromiumPath}
}

var _ domain.DocumentRenderer = (*Client)(nil)

type workerInput struct {
	TemplateType string `json:"templateType"`
	Template     string `json:"template"`
	Data         any    `json:"data"`
	OutPath      string `json:"outPath"`
}

type workerOutput struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

func (c *Client) Render(ctx context.Context, input domain.RenderInput, outPath string) error {
	payload, err := json.Marshal(workerInput{
		TemplateType: string(input.TemplateType),
		Template:     input.Template,
		Data:         input.Data,
		OutPath:      outPath,
	})
	if err != nil {
		return fmt.Errorf("render: build worker input: %w", err)
	}

	cmd := exec.CommandContext(ctx, c.bunPath, "run", c.cliPath)
	cmd.Env = append(cmd.Environ(), "CHROMIUM_PATH="+c.chromiumPath)
	cmd.Stdin = bytes.NewReader(payload)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()

	var result workerOutput
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return fmt.Errorf("render: worker produced unparseable output (run error: %v, stderr: %s, stdout: %s)", runErr, stderr.String(), stdout.String())
	}
	if !result.OK {
		return fmt.Errorf("render: worker reported failure: %s", result.Error)
	}
	if runErr != nil {
		// Shouldn't happen (ok:true with a non-zero exit is a worker
		// bug), but don't silently treat it as success.
		return fmt.Errorf("render: worker reported ok but exited with error: %w", runErr)
	}
	return nil
}
