package render_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/crankyDino/headhunter/api/internal/domain"
	"github.com/crankyDino/headhunter/api/internal/infrastructure/render"
)

// cliPath resolves workers/cv-render/src/cli.ts relative to this
// file, same repo layout the real server relies on.
func cliPath(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not resolve caller for cliPath")
	}
	// internal/infrastructure/render -> api -> repo root -> workers/cv-render/src/cli.ts
	root := filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "..")
	return filepath.Join(root, "workers", "cv-render", "src", "cli.ts")
}

func requireBunAndChromium(t *testing.T) (bunPath, chromiumPath string) {
	t.Helper()
	bunPath, err := exec.LookPath("bun")
	if err != nil {
		t.Skip("bun not on PATH — skipping real worker test")
	}
	chromiumPath = os.Getenv("CHROMIUM_PATH")
	if chromiumPath == "" {
		t.Skip("CHROMIUM_PATH not set — skipping real worker test")
	}
	return bunPath, chromiumPath
}

func TestRenderClient_Render_PlainText_WritesRealFile(t *testing.T) {
	bunPath, chromiumPath := requireBunAndChromium(t)
	client := render.NewClient(bunPath, cliPath(t), chromiumPath)

	outPath := filepath.Join(t.TempDir(), "out.txt")
	err := client.Render(context.Background(), domain.RenderInput{
		TemplateType: domain.TemplateTypePlainText,
		Template:     "{{name}}",
		Data:         map[string]string{"name": "Ashley Example"},
	}, outPath)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !strings.Contains(string(content), "Ashley Example") {
		t.Fatalf("got %q, want the rendered name", content)
	}
}

func TestRenderClient_Render_Handlebars_WritesRealPDF(t *testing.T) {
	bunPath, chromiumPath := requireBunAndChromium(t)
	client := render.NewClient(bunPath, cliPath(t), chromiumPath)

	outPath := filepath.Join(t.TempDir(), "out.pdf")
	err := client.Render(context.Background(), domain.RenderInput{
		TemplateType: domain.TemplateTypeHandlebars,
		Template:     "<html><body><h1>{{name}}</h1></body></html>",
		Data:         map[string]string{"name": "Ashley Example"},
	}, outPath)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}

	content, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if len(content) < 4 || string(content[:4]) != "%PDF" {
		t.Fatalf("got %d bytes not starting with %%PDF — expected a real PDF", len(content))
	}
}

func TestRenderClient_Render_UnknownTemplateType_ReturnsError(t *testing.T) {
	bunPath, chromiumPath := requireBunAndChromium(t)
	client := render.NewClient(bunPath, cliPath(t), chromiumPath)

	outPath := filepath.Join(t.TempDir(), "out.txt")
	err := client.Render(context.Background(), domain.RenderInput{
		TemplateType: "docx",
		Template:     "x",
		Data:         map[string]string{},
	}, outPath)
	if err == nil {
		t.Fatal("expected an error for an unknown template type, got nil")
	}
}
