package render

import (
	"fmt"
	"strings"
	"time"

	"github.com/fredrir/mistral-cli/internal/core"
)

// markdownBody renders every page and concatenates them in order: pages are
// separated by one blank line and the document ends with exactly one newline.
func markdownBody(doc *core.Document, opts core.RenderOptions) (string, []core.Asset, error) {
	replacements, assets, err := markdownImages(doc, opts)
	if err != nil {
		return "", nil, err
	}
	var out strings.Builder
	for i := range doc.Pages {
		if i > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(markdownPage(&doc.Pages[i], replacements[i], opts))
	}
	return strings.TrimRight(out.String(), "\n") + "\n", assets, nil
}

// markdownPage renders one page, trimming the surrounding newlines the API
// emits, rewriting image references and wrapping the header and footer in their
// semantic HTML elements when they were extracted.
func markdownPage(page *core.Page, replacements map[string]string, opts core.RenderOptions) string {
	content := pageContent(page, replacements)
	parts := make([]string, 0, 3)
	if opts.Extraction.Has(core.ExtractHeaders) {
		if header := strings.TrimSpace(page.Header); header != "" {
			parts = append(parts, "<header class=\"page-header\">\n"+header+"\n</header>")
		}
	}
	if content != "" {
		parts = append(parts, content)
	}
	if opts.Extraction.Has(core.ExtractFooters) {
		if footer := strings.TrimSpace(page.Footer); footer != "" {
			parts = append(parts, "<footer class=\"page-footer\">\n"+footer+"\n</footer>")
		}
	}
	return strings.Join(parts, "\n\n")
}

// pageContent rewrites image references and trims the leading and trailing
// newlines the API emits. Only newlines are trimmed, never spaces.
func pageContent(page *core.Page, replacements map[string]string) string {
	return strings.Trim(rewriteImageRefs(page.Markdown, replacements), "\n")
}

// writeFrontMatter appends the YAML front matter shared by standalone markdown.
// String values use Go %q, whose escapes are valid inside YAML double quotes.
func writeFrontMatter(out *strings.Builder, doc *core.Document, opts core.RenderOptions) {
	pageCount := opts.PageCount
	if pageCount == 0 {
		pageCount = len(doc.Pages)
	}
	out.WriteString("---\n")
	fmt.Fprintf(out, "title: %q\n", opts.Title)
	fmt.Fprintf(out, "source: %q\n", opts.Source)
	fmt.Fprintf(out, "model: %q\n", reportModel(doc, opts))
	fmt.Fprintf(out, "pages: %d\n", pageCount)
	fmt.Fprintf(out, "generated_at: %q\n", time.Now().UTC().Format(time.RFC3339))
	out.WriteString("---\n\n")
}
