package render

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/yuin/goldmark"
	"time"

	"github.com/fredrir/mistral-cli/internal/core"
)

func TestStandaloneMarkdownFrontMatter(t *testing.T) {
	doc := &core.Document{
		Model: "mistral-ocr-4-1",
		Pages: []core.Page{
			{Markdown: "# One\n\n"},
			{Markdown: "# Two\n"},
		},
	}
	opts := core.RenderOptions{
		Format:    core.FormatStandaloneMarkdown,
		Title:     `Report "Q1" \ final`,
		Source:    `docs\q1.pdf`,
		PageCount: 2,
	}
	rendered, err := Renderers()[core.FormatStandaloneMarkdown].Render(doc, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	body := string(rendered.Body)

	closing := strings.Index(body, "\n---\n\n")
	if closing < 0 {
		t.Fatalf("front matter is not closed by a blank line:\n%s", body)
	}
	header := body[:closing]
	if !strings.HasPrefix(header, "---\n") {
		t.Fatalf("front matter does not start with ---:\n%s", header)
	}
	lines := strings.Split(header, "\n")
	if len(lines) != 6 {
		t.Fatalf("front matter has %d lines, want 6:\n%s", len(lines), header)
	}

	wantLines := []string{
		"---",
		`title: "Report \"Q1\" \\ final"`,
		`source: "docs\\q1.pdf"`,
		`model: "mistral-ocr-4-1"`,
		"pages: 2",
	}
	for i, want := range wantLines {
		if lines[i] != want {
			t.Errorf("front matter line %d = %q, want %q", i, lines[i], want)
		}
	}

	const generatedPrefix = `generated_at: "`
	if !strings.HasPrefix(lines[5], generatedPrefix) || !strings.HasSuffix(lines[5], `"`) {
		t.Fatalf("generated_at line = %q", lines[5])
	}
	generated := strings.TrimSuffix(strings.TrimPrefix(lines[5], generatedPrefix), `"`)
	stamp, err := time.Parse(time.RFC3339, generated)
	if err != nil {
		t.Fatalf("generated_at %q is not RFC3339: %v", generated, err)
	}
	if stamp.Location() != time.UTC {
		t.Fatalf("generated_at location = %v, want UTC", stamp.Location())
	}

	if want := "# One\n\n# Two\n"; body[closing+len("\n---\n\n"):] != want {
		t.Fatalf("body = %q, want %q", body[closing+len("\n---\n\n"):], want)
	}
}

func TestStandaloneMarkdownFrontMatterEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		doc     *core.Document
		opts    core.RenderOptions
		checks  []string
		notWant []string
	}{
		{
			name: "empty document",
			doc:  &core.Document{},
			opts: core.RenderOptions{Title: "Empty", Source: "empty.pdf"},
			checks: []string{
				"---\ntitle: \"Empty\"\nsource: \"empty.pdf\"\nmodel: \"\"\npages: 0\n",
				"---\n\n",
			},
		},
		{
			name: "page count falls back to the document",
			doc: &core.Document{
				Model: "mistral-ocr-2512",
				Pages: []core.Page{{Markdown: "a"}, {Markdown: "b"}},
			},
			opts:   core.RenderOptions{Title: "Fallback"},
			checks: []string{"model: \"mistral-ocr-2512\"\n", "pages: 2\n"},
		},
		{
			name: "explicit page count wins",
			doc:  &core.Document{Pages: []core.Page{{Markdown: "a"}}},
			opts: core.RenderOptions{PageCount: 7},
			checks: []string{
				"pages: 7\n",
			},
		},
		{
			name: "trims surrounding page newlines",
			doc: &core.Document{Pages: []core.Page{
				{Markdown: "\n\n# One\n\n\n"},
				{Markdown: "\nTwo\n\n"},
			}},
			checks:  []string{"\n---\n\n# One\n\nTwo\n"},
			notWant: []string{"---\n\n\n"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Format = core.FormatStandaloneMarkdown
			rendered, err := Renderers()[core.FormatStandaloneMarkdown].Render(tt.doc, tt.opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			body := string(rendered.Body)
			for _, check := range tt.checks {
				if !strings.Contains(body, check) {
					t.Errorf("body does not contain %q:\n%s", check, body)
				}
			}
			for _, notWant := range tt.notWant {
				if strings.Contains(body, notWant) {
					t.Errorf("body unexpectedly contains %q:\n%s", notWant, body)
				}
			}
		})
	}
}

func TestRewrittenImageLinkParsesAsImage(t *testing.T) {
	doc := &core.Document{Pages: []core.Page{{
		Markdown: "![figure](img-0.png)\n",
		Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64.StdEncoding.EncodeToString([]byte("data"))}},
	}}}
	rendered, err := Renderers()[core.FormatInlineMarkdown].Render(doc, core.RenderOptions{
		Format:     core.FormatInlineMarkdown,
		Extraction: core.ExtractImages,
		ImageDir:   "my report (1)_images",
	})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	var html bytes.Buffer
	if err := goldmark.New().Convert(rendered.Body, &html); err != nil {
		t.Fatalf("goldmark: %v", err)
	}
	if !strings.Contains(html.String(), "<img") {
		t.Fatalf("rewritten image link did not parse as an image:\n%s\n%s", rendered.Body, html.String())
	}
}
