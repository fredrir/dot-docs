package render

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/fredrir/mistral-cli/internal/core"
)

func floatPtr(v float64) *float64 { return &v }

func decodeReport(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var report map[string]any
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("confidence JSON does not unmarshal: %v\n%s", err, data)
	}
	return report
}

func reportPages(t *testing.T, report map[string]any) []map[string]any {
	t.Helper()
	raw, ok := report["pages"].([]any)
	if !ok {
		t.Fatalf("pages = %#v, want an array", report["pages"])
	}
	pages := make([]map[string]any, len(raw))
	for i, page := range raw {
		entry, ok := page.(map[string]any)
		if !ok {
			t.Fatalf("page %d = %#v, want an object", i, page)
		}
		pages[i] = entry
	}
	return pages
}

func assertAbsent(t *testing.T, object map[string]any, key string) {
	t.Helper()
	if value, ok := object[key]; ok {
		t.Errorf("key %q = %#v, want it omitted", key, value)
	}
}

func assertNumber(t *testing.T, object map[string]any, key string, want float64) {
	t.Helper()
	value, ok := object[key].(float64)
	if !ok {
		t.Fatalf("key %q = %#v, want a number", key, object[key])
	}
	if value != want {
		t.Errorf("key %q = %v, want %v", key, value, want)
	}
}

func TestConfidenceSidecar(t *testing.T) {
	tests := []struct {
		name  string
		level core.ConfidenceLevel
		doc   *core.Document
		check func(t *testing.T, pages []map[string]any)
	}{
		{
			name:  "page granularity omits words and blocks",
			level: core.ConfidencePage,
			doc: &core.Document{
				Model: "mistral-ocr-4-1",
				Pages: []core.Page{
					{
						Confidence: &core.PageConfidence{
							Average: floatPtr(0.92),
							Minimum: floatPtr(0.71),
							Words:   []core.WordConfidence{{Text: "ignored", Confidence: 0.5}},
						},
						Blocks: []core.Block{{
							Type:       "text",
							Content:    "ignored",
							Confidence: &core.BlockConfidence{AverageContent: floatPtr(0.5)},
						}},
					},
					{Markdown: "no scores"},
				},
			},
			check: func(t *testing.T, pages []map[string]any) {
				if len(pages) != 1 {
					t.Fatalf("pages = %d, want 1", len(pages))
				}
				page := pages[0]
				assertNumber(t, page, "page", 1)
				assertNumber(t, page, "average", 0.92)
				assertNumber(t, page, "minimum", 0.71)
				assertAbsent(t, page, "words")
				assertAbsent(t, page, "blocks")
			},
		},
		{
			name:  "block granularity includes blocks and omits words",
			level: core.ConfidenceBlock,
			doc: &core.Document{
				Model: "mistral-ocr-4-1",
				Pages: []core.Page{
					{
						Confidence: &core.PageConfidence{
							Average: floatPtr(0.9),
							Minimum: floatPtr(0.8),
							Words:   []core.WordConfidence{{Text: "ignored", Confidence: 0.5}},
						},
						Blocks: []core.Block{
							{
								Type:    "text",
								Content: "Hello",
								Confidence: &core.BlockConfidence{
									AverageContent: floatPtr(0.95),
									MinimumContent: floatPtr(0.85),
									BlockType:      floatPtr(0.99),
								},
							},
							{Type: "image", Content: "ignored"},
						},
					},
					{
						Blocks: []core.Block{{
							Type:       "table",
							Content:    "| a |",
							Confidence: &core.BlockConfidence{AverageContent: floatPtr(0.7)},
						}},
					},
					{Markdown: "no scores"},
				},
			},
			check: func(t *testing.T, pages []map[string]any) {
				if len(pages) != 2 {
					t.Fatalf("pages = %d, want 2", len(pages))
				}
				first := pages[0]
				assertNumber(t, first, "page", 1)
				assertNumber(t, first, "average", 0.9)
				assertNumber(t, first, "minimum", 0.8)
				assertAbsent(t, first, "words")
				blocks, ok := first["blocks"].([]any)
				if !ok || len(blocks) != 1 {
					t.Fatalf("first page blocks = %#v, want one block", first["blocks"])
				}
				block := blocks[0].(map[string]any)
				if block["type"] != "text" || block["content"] != "Hello" {
					t.Errorf("block = %#v", block)
				}
				assertNumber(t, block, "average", 0.95)
				assertNumber(t, block, "minimum", 0.85)
				assertNumber(t, block, "block_type", 0.99)

				second := pages[1]
				assertNumber(t, second, "page", 2)
				assertAbsent(t, second, "average")
				assertAbsent(t, second, "minimum")
				assertAbsent(t, second, "words")
				blocks, ok = second["blocks"].([]any)
				if !ok || len(blocks) != 1 {
					t.Fatalf("second page blocks = %#v, want one block", second["blocks"])
				}
				block = blocks[0].(map[string]any)
				if block["type"] != "table" || block["content"] != "| a |" {
					t.Errorf("block = %#v", block)
				}
				assertNumber(t, block, "average", 0.7)
				assertAbsent(t, block, "minimum")
				assertAbsent(t, block, "block_type")
			},
		},
		{
			name:  "word granularity includes words and omits blocks",
			level: core.ConfidenceWord,
			doc: &core.Document{
				Model: "mistral-ocr-4-1",
				Pages: []core.Page{
					{
						Confidence: &core.PageConfidence{
							Average: floatPtr(0.9),
							Minimum: floatPtr(0.5),
							Words: []core.WordConfidence{
								{Text: "Hello", Confidence: 0.98, StartIndex: 0},
								{Text: "world", Confidence: 0.88, StartIndex: 6},
							},
						},
						Blocks: []core.Block{{
							Type:       "text",
							Content:    "Hello world",
							Confidence: &core.BlockConfidence{AverageContent: floatPtr(0.9)},
						}},
					},
					{Markdown: "no scores"},
				},
			},
			check: func(t *testing.T, pages []map[string]any) {
				if len(pages) != 1 {
					t.Fatalf("pages = %d, want 1", len(pages))
				}
				page := pages[0]
				assertNumber(t, page, "page", 1)
				assertNumber(t, page, "average", 0.9)
				assertNumber(t, page, "minimum", 0.5)
				assertAbsent(t, page, "blocks")
				words, ok := page["words"].([]any)
				if !ok || len(words) != 2 {
					t.Fatalf("words = %#v, want two words", page["words"])
				}
				first := words[0].(map[string]any)
				if first["text"] != "Hello" {
					t.Errorf("first word text = %#v", first["text"])
				}
				assertNumber(t, first, "confidence", 0.98)
				assertNumber(t, first, "start_index", 0)
				second := words[1].(map[string]any)
				if second["text"] != "world" {
					t.Errorf("second word text = %#v", second["text"])
				}
				assertNumber(t, second, "start_index", 6)
			},
		},
		{
			name:  "pages without scores are omitted",
			level: core.ConfidencePage,
			doc: &core.Document{Pages: []core.Page{
				{Markdown: "no scores"},
				{Confidence: &core.PageConfidence{Average: floatPtr(0.5)}},
				{Confidence: &core.PageConfidence{}},
			}},
			check: func(t *testing.T, pages []map[string]any) {
				if len(pages) != 1 {
					t.Fatalf("pages = %d, want 1", len(pages))
				}
				assertNumber(t, pages[0], "page", 2)
				assertNumber(t, pages[0], "average", 0.5)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rendered, err := Renderers()[core.FormatInlineMarkdown].Render(tt.doc, core.RenderOptions{
				Format:     core.FormatInlineMarkdown,
				Confidence: tt.level,
			})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if rendered.Confidence == nil {
				t.Fatal("confidence sidecar is nil")
			}
			raw := string(rendered.Confidence)
			if !strings.HasPrefix(raw, "{\n  \"model\": ") {
				t.Fatalf("sidecar is not 2-space indented:\n%s", raw)
			}
			report := decodeReport(t, rendered.Confidence)
			if report["model"] != tt.doc.Model {
				t.Errorf("model = %#v, want %q", report["model"], tt.doc.Model)
			}
			if report["granularity"] != tt.level.String() {
				t.Errorf("granularity = %#v, want %q", report["granularity"], tt.level.String())
			}
			modelIndex := strings.Index(raw, "\"model\":")
			granularityIndex := strings.Index(raw, "\"granularity\":")
			pagesIndex := strings.Index(raw, "\"pages\":")
			if !(modelIndex < granularityIndex && granularityIndex < pagesIndex) {
				t.Errorf("top-level keys are not in contract order:\n%s", raw)
			}
			tt.check(t, reportPages(t, report))
		})
	}
}

func TestConfidenceNoneIsNil(t *testing.T) {
	for format, renderer := range Renderers() {
		t.Run(format.String(), func(t *testing.T) {
			rendered, err := renderer.Render(&core.Document{Pages: []core.Page{{
				Confidence: &core.PageConfidence{Average: floatPtr(0.9)},
			}}}, core.RenderOptions{Format: format, Confidence: core.ConfidenceNone})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if rendered.Confidence != nil {
				t.Fatalf("confidence = %q, want nil", rendered.Confidence)
			}
		})
	}
}

func TestConfidenceSidecarForAllFormats(t *testing.T) {
	doc := &core.Document{
		Model: "mistral-ocr-2512",
		Pages: []core.Page{{Confidence: &core.PageConfidence{Average: floatPtr(0.8)}}},
	}
	for format, renderer := range Renderers() {
		t.Run(format.String(), func(t *testing.T) {
			rendered, err := renderer.Render(doc, core.RenderOptions{
				Format:     format,
				Confidence: core.ConfidencePage,
			})
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			if !strings.Contains(string(rendered.Confidence), `"granularity": "page"`) {
				t.Fatalf("sidecar = %q", rendered.Confidence)
			}
		})
	}
}
