package render

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"strings"

	"github.com/fredrir/dot-docs/internal/core"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
)

//go:embed styles.css
var stylesheet string

var markdownConverter = goldmark.New(
	goldmark.WithExtensions(extension.GFM),
	goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
)

var documentTemplate = template.Must(template.New("document").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Title}}</title>
<style>
{{.Styles}}
</style>
</head>
<body>
<main class="document">
{{range .Pages}}<section class="page" data-page="{{.Number}}">
{{- if .Header}}
<header class="page-header">
{{.Header}}
</header>
{{- end}}
{{.Body}}
{{- if .Footer}}
<footer class="page-footer">
{{.Footer}}
</footer>
{{- end}}
</section>
{{end}}</main>
</body>
</html>
`))

type htmlPage struct {
	Number int
	Header template.HTML
	Body   template.HTML
	Footer template.HTML
}

type htmlDocument struct {
	Title  string
	Styles template.CSS
	Pages  []htmlPage
}

func renderHTML(doc *core.Document, opts core.RenderOptions) ([]byte, error) {
	numbers := pageNumbers(doc)
	pages := make([]htmlPage, 0, len(doc.Pages))
	for i := range doc.Pages {
		page := &doc.Pages[i]
		uris, err := pageDataURIs(page)
		if err != nil {
			return nil, err
		}
		body, err := convertMarkdown(pageContent(page, uris))
		if err != nil {
			return nil, err
		}
		header, footer, err := convertedFurniture(page, opts)
		if err != nil {
			return nil, err
		}
		pages = append(pages, htmlPage{
			Number: numbers[i],
			Header: header,
			Body:   body,
			Footer: footer,
		})
	}

	var out bytes.Buffer
	err := documentTemplate.Execute(&out, htmlDocument{
		Title:  opts.Title,
		Styles: template.CSS(stylesheet),
		Pages:  pages,
	})
	if err != nil {
		return nil, fmt.Errorf("execute html template: %w", err)
	}
	return out.Bytes(), nil
}

func pageDataURIs(page *core.Page) (map[string]string, error) {
	uris := make(map[string]string, len(page.Images))
	for _, img := range page.Images {
		if !imageHasData(img) {
			continue
		}
		decoded, err := decodeImage(img)
		if err != nil {
			return nil, err
		}
		uris[img.ID] = "data:" + decoded.mime + ";base64," + base64.StdEncoding.EncodeToString(decoded.data)
	}
	return uris, nil
}

func convertedFurniture(page *core.Page, opts core.RenderOptions) (header, footer template.HTML, err error) {
	if opts.Extraction.Has(core.ExtractHeaders) {
		if text := strings.TrimSpace(page.Header); text != "" {
			converted, err := convertMarkdown(text)
			if err != nil {
				return "", "", err
			}
			header = converted
		}
	}
	if opts.Extraction.Has(core.ExtractFooters) {
		if text := strings.TrimSpace(page.Footer); text != "" {
			converted, err := convertMarkdown(text)
			if err != nil {
				return "", "", err
			}
			footer = converted
		}
	}
	return header, footer, nil
}

func convertMarkdown(source string) (template.HTML, error) {
	var out bytes.Buffer
	if err := markdownConverter.Convert([]byte(source), &out); err != nil {
		return "", fmt.Errorf("convert markdown: %w", err)
	}
	return template.HTML(out.String()), nil
}
