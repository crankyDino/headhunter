package domain

import "context"

// RenderInput is what the worker needs to produce one rendered
// document — mirrors workers/cv-render/src/renderDocument.ts's
// RenderDocumentInput exactly; keep both in sync if either changes.
type RenderInput struct {
	TemplateType TemplateType
	// Template is the raw template content (Handlebars markup or
	// plain text), downloaded from Storage by the caller.
	Template string
	// Data is marshaled to JSON and passed to the worker — build it
	// from CV data with real contact details included (this is the
	// document a user downloads/submits, never passed through
	// StripForLLM; that firewall exists for domain.AlignmentScorer
	// only, not this seam).
	Data any
}

// DocumentRenderer is the seam for the Bun/Chromium rendering worker
// — a true edge (a subprocess + an external binary), mocked in tests
// rather than exercised for real at the unit-test layer, same as
// every other external integration. Render writes the finished
// document to outPath; the caller is responsible for reading/
// streaming it from there.
type DocumentRenderer interface {
	Render(ctx context.Context, input RenderInput, outPath string) error
}
