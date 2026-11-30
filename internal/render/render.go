package render

import (
	"fmt"
	"strings"

	"github.com/fredrir/dot-docs/internal/core"
)

func Renderers() map[core.Format]core.Renderer {
	return map[core.Format]core.Renderer{
		core.FormatInlineMarkdown:     inlineMarkdownRenderer{},
		core.FormatStandaloneMarkdown: standaloneMarkdownRenderer{},
		core.FormatStandaloneHTML:     htmlRenderer{},
	}
}

func document(doc *core.Document) *core.Document {
	if doc == nil {
		return &core.Document{}
	}
	return doc
}

func reportModel(doc *core.Document, opts core.RenderOptions) string {
	if opts.Model != "" {
		return opts.Model
	}
	return doc.Model
}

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
