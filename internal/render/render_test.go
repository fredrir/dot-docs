package render

import (
	"strings"
	"testing"

	"github.com/fredrir/mistral-cli/internal/core"
)

func TestRenderersCoversSupportedFormats(t *testing.T) {
	renderers := Renderers()
	for _, format := range []core.Format{
		core.FormatInlineMarkdown,
		core.FormatStandaloneMarkdown,
		core.FormatStandaloneHTML,
	} {
		if renderers[format] == nil {
			t.Fatalf("no renderer for %s", format)
		}
	}
	if len(renderers) != 3 {
		t.Fatalf("Renderers() has %d entries, want 3", len(renderers))
	}
}

func TestInlineMarkdown(t *testing.T) {
	tests := []struct {
		name  string
		pages []core.Page
		opts  core.RenderOptions
		want  string
	}{
		{
			name: "joins pages with one blank line and trims page endings",
			pages: []core.Page{
				{Markdown: "# One\n\n"},
				{Markdown: "Two\n\n\n"},
			},
			want: "# One\n\nTwo\n",
		},
		{
			name: "trims leading and trailing newlines",
			pages: []core.Page{
				{Markdown: "\n\n# One\n\n\n"},
				{Markdown: "\nTwo\n\n"},
			},
			want: "# One\n\nTwo\n",
		},
		{
			name:  "preserves internal blank lines",
			pages: []core.Page{{Markdown: "a\n\nb\n\n"}},
			want:  "a\n\nb\n",
		},
		{
			name:  "single trailing newline for blank page",
			pages: []core.Page{{Markdown: "\n\n"}},
			want:  "\n",
		},
		{
			name:  "empty document",
			pages: nil,
			want:  "\n",
		},
		{
			name: "header and footer wrappers",
			pages: []core.Page{{
				Markdown: "Body\n",
				Header:   "Header",
				Footer:   "Footer",
			}},
			opts: core.RenderOptions{Extraction: core.ExtractHeaders | core.ExtractFooters},
			want: "<header class=\"page-header\">\nHeader\n</header>\n\n" +
				"Body\n\n" +
				"<footer class=\"page-footer\">\nFooter\n</footer>\n",
		},
		{
			name: "header and footer ignored unless extracted",
			pages: []core.Page{{
				Markdown: "Body\n",
				Header:   "Header",
				Footer:   "Footer",
			}},
			want: "Body\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Format = core.FormatInlineMarkdown
			rendered, err := Renderers()[core.FormatInlineMarkdown].Render(&core.Document{Pages: tt.pages}, tt.opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if got := string(rendered.Body); got != tt.want {
				t.Fatalf("body = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPageNumbers(t *testing.T) {
	tests := []struct {
		name  string
		pages []core.Page
		want  []int
	}{
		{"empty", nil, []int{}},
		{"zero based indexes", []core.Page{{Index: 0}, {Index: 1}}, []int{1, 2}},
		{"selection keeps original numbers", []core.Page{{Index: 4}, {Index: 5}}, []int{5, 6}},
		{"gaps are preserved", []core.Page{{Index: 0}, {Index: 2}}, []int{1, 3}},
		{"missing indexes fall back to positions", []core.Page{{}, {}}, []int{1, 2}},
		{"invalid index falls back to positions", []core.Page{{Index: -1}, {Index: 1}}, []int{1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pageNumbers(&core.Document{Pages: tt.pages})
			if len(got) != len(tt.want) {
				t.Fatalf("pageNumbers() = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("pageNumbers() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestEmptyDocumentAllFormats(t *testing.T) {
	for format, renderer := range Renderers() {
		t.Run(format.String(), func(t *testing.T) {
			rendered, err := renderer.Render(&core.Document{}, core.RenderOptions{Format: format})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if len(rendered.Body) == 0 {
				t.Fatal("body is empty")
			}
			if len(rendered.Assets) != 0 {
				t.Fatalf("assets = %d, want 0", len(rendered.Assets))
			}
			if rendered.Confidence != nil {
				t.Fatal("confidence sidecar should be nil when not requested")
			}
			switch format {
			case core.FormatStandaloneMarkdown:
				if !strings.Contains(string(rendered.Body), "pages: 0\n") {
					t.Fatalf("front matter does not report zero pages:\n%s", rendered.Body)
				}
			case core.FormatStandaloneHTML:
				if !strings.HasPrefix(string(rendered.Body), "<!DOCTYPE html>") {
					t.Fatalf("body does not start with a doctype:\n%s", rendered.Body)
				}
				if !strings.Contains(string(rendered.Body), "</html>") {
					t.Fatal("body is not a complete HTML document")
				}
			}
		})
	}
}

func TestNilDocument(t *testing.T) {
	for format, renderer := range Renderers() {
		t.Run(format.String(), func(t *testing.T) {
			if _, err := renderer.Render(nil, core.RenderOptions{Format: format}); err != nil {
				t.Fatalf("Render(nil) error = %v", err)
			}
		})
	}
}
