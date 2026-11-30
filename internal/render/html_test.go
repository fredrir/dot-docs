package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fredrir/mistral-cli/internal/core"
)

func TestStandaloneHTML(t *testing.T) {
	doc := &core.Document{
		Model: "mistral-ocr-4-1",
		Pages: []core.Page{
			{
				Markdown: "# Heading\n\n" +
					"| Name | Value |\n| --- | --- |\n| a | 1 |\n\n" +
					"~~old~~ and https://example.com\n\n" +
					"<div class=\"raw\">raw</div>\n\n" +
					"![figure](img-0.png)\n",
				Images: []core.Image{{ID: "img-0.png", ImageBase64: base64String("first")}},
				Header: "<span>Top</span>",
				Footer: "Footer **bold**",
			},
			{
				Markdown: "![missing](missing.png)\n\n![second](img-1.png)\n",
				Images:   []core.Image{{ID: "img-1.png", ImageBase64: base64String("second")}},
			},
		},
	}
	rendered, err := Renderers()[core.FormatStandaloneHTML].Render(doc, core.RenderOptions{
		Format:     core.FormatStandaloneHTML,
		Extraction: core.ExtractImages | core.ExtractHeaders | core.ExtractFooters,
		Title:      `<Report & "Q1">`,
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if len(rendered.Assets) != 0 {
		t.Fatalf("HTML assets = %d, want 0", len(rendered.Assets))
	}
	if rendered.Confidence != nil {
		t.Fatal("confidence sidecar should be nil when not requested")
	}
	body := string(rendered.Body)

	checks := []string{
		"<!DOCTYPE html>",
		"<html>",
		"<meta charset=\"utf-8\">",
		"<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">",
		"<style>",
		"max-width: 52rem",
		"</style>",
		"<body>",
		"</html>",
		"<section class=\"page\" data-page=\"1\">",
		"<section class=\"page\" data-page=\"2\">",
		"<h1>Heading</h1>",
		"<table>",
		"<th>Name</th>",
		"<td>a</td>",
		"<del>old</del>",
		"<a href=\"https://example.com\">",
		"<div class=\"raw\">raw</div>",
		"<header class=\"page-header\">",
		"<span>Top</span>",
		"<footer class=\"page-footer\">",
		"<strong>bold</strong>",
		"missing.png",
		"&lt;Report",
	}
	for _, check := range checks {
		if !strings.Contains(body, check) {
			t.Errorf("HTML does not contain %q", check)
		}
	}
	if strings.Contains(body, "_images/") {
		t.Error("HTML contains an external image directory")
	}
	if strings.Contains(body, "img-0.png") || strings.Contains(body, "img-1.png") {
		t.Error("HTML still references an image by its API id")
	}
	if got := strings.Count(body, "data:image/png;base64,"); got != 2 {
		t.Errorf("data URIs = %d, want 2", got)
	}
	if got := strings.Count(body, "<section class=\"page\""); got != 2 {
		t.Errorf("page sections = %d, want 2", got)
	}
	if strings.Contains(body, "<title><Report") {
		t.Error("title was not escaped")
	}
}

func TestStandaloneHTMLWithoutExtractedFurniture(t *testing.T) {
	doc := &core.Document{Pages: []core.Page{{
		Markdown: "Body\n\n![figure](img-0.png)",
		Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("data")}},
		Header:   "Top",
		Footer:   "Bottom",
	}}}
	rendered, err := Renderers()[core.FormatStandaloneHTML].Render(doc, core.RenderOptions{
		Format:     core.FormatStandaloneHTML,
		Extraction: core.ExtractImages,
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	body := string(rendered.Body)
	if strings.Contains(body, "<header class=\"page-header\">") || strings.Contains(body, "<footer class=\"page-footer\">") {
		t.Fatalf("furniture rendered without extraction:\n%s", body)
	}
	if !strings.Contains(body, "data:image/png;base64,") {
		t.Fatal("image payload was not embedded")
	}
}

func TestStandaloneHTMLKeepsReferenceWithoutPayload(t *testing.T) {
	doc := &core.Document{Pages: []core.Page{{
		Markdown: "![figure](empty.png)",
		Images:   []core.Image{{ID: "empty.png"}},
	}}}
	rendered, err := Renderers()[core.FormatStandaloneHTML].Render(doc, core.RenderOptions{
		Format:     core.FormatStandaloneHTML,
		Extraction: core.ExtractImages,
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	body := string(rendered.Body)
	if !strings.Contains(body, "empty.png") {
		t.Fatal("reference without a payload was lost")
	}
	if strings.Contains(body, "data:image/") {
		t.Fatal("reference without a payload was turned into a data URI")
	}
}

func TestStandaloneHTMLTrimsPageNewlines(t *testing.T) {
	renderPage := func(markdown string) []byte {
		t.Helper()
		rendered, err := Renderers()[core.FormatStandaloneHTML].Render(
			&core.Document{Pages: []core.Page{{Markdown: markdown}}},
			core.RenderOptions{Format: core.FormatStandaloneHTML},
		)
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}
		return rendered.Body
	}
	trimmed := renderPage("Body")
	untrimmed := renderPage("\n\nBody\n\n\n")
	if !bytes.Equal(trimmed, untrimmed) {
		t.Fatalf("leading/trailing newlines changed the HTML output:\n%s", untrimmed)
	}
	if strings.Contains(string(untrimmed), "<p></p>") {
		t.Fatal("HTML contains an empty paragraph")
	}
}

func TestStandaloneHTMLEscapesTitle(t *testing.T) {
	doc := &core.Document{Pages: []core.Page{{Markdown: "Body"}}}
	rendered, err := Renderers()[core.FormatStandaloneHTML].Render(doc, core.RenderOptions{
		Format: core.FormatStandaloneHTML,
		Title:  `</title><script>alert("x")</script>`,
	})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	body := string(rendered.Body)
	if strings.Contains(body, "<script>") {
		t.Fatalf("title injected a script element:\n%s", body)
	}
	if !strings.Contains(body, "&lt;") {
		t.Fatalf("title was not HTML escaped:\n%s", body)
	}
}
