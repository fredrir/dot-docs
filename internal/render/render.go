// Package render turns OCR documents into output artifacts.
//
// Renderers are pure: they never touch the filesystem or the network. Output is
// deterministic apart from the generated_at timestamp in standalone markdown.
package render

import (
	"fmt"
	"strings"

	"github.com/fredrir/mistral-cli/internal/core"
)

// Renderers returns one renderer for every supported output format.
func Renderers() map[core.Format]core.Renderer {
	return map[core.Format]core.Renderer{
		core.FormatInlineMarkdown:     inlineMarkdownRenderer{},
		core.FormatStandaloneMarkdown: standaloneMarkdownRenderer{},
		core.FormatStandaloneHTML:     htmlRenderer{},
	}
}

// document guards against a nil document so every renderer can treat it as an
// empty one instead of panicking.
func document(doc *core.Document) *core.Document {
	if doc == nil {
		return &core.Document{}
	}
	return doc
}

// reportModel prefers the resolved model carried by the options and falls back
// to the model reported by the API.
func reportModel(doc *core.Document, opts core.RenderOptions) string {
	if opts.Model != "" {
		return opts.Model
	}
	return doc.Model
}

// pageNumbers returns the 1-based number of every page. Page.Index is used when
// the document carries unique, valid indexes (so --pages selections keep their
// original numbers); otherwise positions are used.
func pageNumbers(doc *core.Document) []int {
	numbers := make([]int, len(doc.Pages))
	seen := make(map[int]bool, len(doc.Pages))
	for i := range doc.Pages {
		number := doc.Pages[i].Index + 1
		if number < 1 || seen[number] {
			for j := range numbers {
				numbers[j] = j + 1
			}
			return numbers
		}
		seen[number] = true
		numbers[i] = number
	}
	return numbers
}

// inlineMarkdownRenderer writes page markdown as a plain .md file.
type inlineMarkdownRenderer struct{}

func (inlineMarkdownRenderer) Render(doc *core.Document, opts core.RenderOptions) (core.Rendered, error) {
	doc = document(doc)
	body, assets, err := markdownBody(doc, opts)
	if err != nil {
		return core.Rendered{}, err
	}
	confidence, err := confidenceJSON(doc, opts)
	if err != nil {
		return core.Rendered{}, err
	}
	return core.Rendered{Body: []byte(body), Assets: assets, Confidence: confidence}, nil
}

// standaloneMarkdownRenderer writes the markdown body behind YAML front matter.
type standaloneMarkdownRenderer struct{}

func (standaloneMarkdownRenderer) Render(doc *core.Document, opts core.RenderOptions) (core.Rendered, error) {
	doc = document(doc)
	body, assets, err := markdownBody(doc, opts)
	if err != nil {
		return core.Rendered{}, err
	}
	confidence, err := confidenceJSON(doc, opts)
	if err != nil {
		return core.Rendered{}, err
	}
	var out strings.Builder
	writeFrontMatter(&out, doc, opts)
	out.WriteString(body)
	return core.Rendered{Body: []byte(out.String()), Assets: assets, Confidence: confidence}, nil
}

// htmlRenderer writes one self contained HTML document.
type htmlRenderer struct{}

func (htmlRenderer) Render(doc *core.Document, opts core.RenderOptions) (core.Rendered, error) {
	doc = document(doc)
	body, err := renderHTML(doc, opts)
	if err != nil {
		return core.Rendered{}, fmt.Errorf("render %s: %w", core.FormatStandaloneHTML, err)
	}
	confidence, err := confidenceJSON(doc, opts)
	if err != nil {
		return core.Rendered{}, err
	}
	return core.Rendered{Body: body, Confidence: confidence}, nil
}
