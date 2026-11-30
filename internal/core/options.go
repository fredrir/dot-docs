package core

import (
	"errors"
	"fmt"

	"sort"
	"strconv"
	"strings"
)

// Format is the shape of the rendered output.
type Format uint8

const (
	// FormatInlineMarkdown is the default: page markdown concatenated into a
	// plain .md file, with extracted images referenced as sibling files.
	FormatInlineMarkdown Format = iota
	// FormatStandaloneMarkdown is a complete .md document: YAML front matter
	// with document metadata, then the same content as FormatInlineMarkdown.
	FormatStandaloneMarkdown
	// FormatStandaloneHTML is a self-contained .html document: embedded CSS
	// and embedded images, no external assets.
	FormatStandaloneHTML
)

func (f Format) String() string {
	switch f {
	case FormatInlineMarkdown:
		return "inline-markdown"
	case FormatStandaloneMarkdown:
		return "standalone-markdown"
	case FormatStandaloneHTML:
		return "standalone-html"
	default:
		return "unknown"
	}
}

// Extension is the output file extension, including the leading dot.
func (f Format) Extension() string {
	if f == FormatStandaloneHTML {
		return ".html"
	}
	return ".md"
}

// Extraction is a bit set of content the request asks the API to pull out of
// the page flow.
type Extraction uint8

const (
	// ExtractImages asks for image payloads so they can be written as files.
	ExtractImages Extraction = 1 << iota
	// ExtractHeaders moves page headers into Page.Header.
	ExtractHeaders
	// ExtractFooters moves page footers into Page.Footer.
	ExtractFooters

	// DefaultExtraction mirrors the OCR playground default: images only.
	DefaultExtraction = ExtractImages
)

// ParseExtraction parses a comma separated list such as "images,header,footer".
// An empty list or "none" yields no extraction.
func ParseExtraction(spec string) (Extraction, error) {
	var e Extraction
	for _, raw := range strings.Split(spec, ",") {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "", "none":
			continue
		case "images", "image":
			e |= ExtractImages
		case "header", "headers":
			e |= ExtractHeaders
		case "footer", "footers":
			e |= ExtractFooters
		default:
			return 0, fmt.Errorf("invalid --extract value %q: want images, header or footer", strings.TrimSpace(raw))
		}
	}
	return e, nil
}

// Has reports whether every bit in want is set.
func (e Extraction) Has(want Extraction) bool { return e&want == want }

func (e Extraction) String() string {
	var parts []string
	for _, part := range []struct {
		bit  Extraction
		name string
	}{
		{ExtractImages, "images"},
		{ExtractHeaders, "header"},
		{ExtractFooters, "footer"},
	} {
		if e.Has(part.bit) {
			parts = append(parts, part.name)
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ",")
}

// ConfidenceLevel selects the confidence scores requested from the API.
type ConfidenceLevel uint8

const (
	ConfidenceNone ConfidenceLevel = iota
	ConfidencePage
	ConfidenceBlock
	ConfidenceWord
)

func (c ConfidenceLevel) String() string {
	switch c {
	case ConfidenceNone:
		return "none"
	case ConfidencePage:
		return "page"
	case ConfidenceBlock:
		return "block"
	case ConfidenceWord:
		return "word"
	default:
		return "unknown"
	}
}

// ParseConfidence parses a --confidence-scores value.
func ParseConfidence(spec string) (ConfidenceLevel, error) {
	switch strings.ToLower(strings.TrimSpace(spec)) {
	case "", "none":
		return ConfidenceNone, nil
	case "page":
		return ConfidencePage, nil
	case "block":
		return ConfidenceBlock, nil
	case "word":
		return ConfidenceWord, nil
	default:
		return 0, fmt.Errorf("invalid --confidence-scores value %q: want none, page, block or word", spec)
	}
}

// ParsePages parses a human page selection such as "1-4,6-7" and returns the
// zero-based, de-duplicated, ascending page indexes the API expects. Page
// numbers on the command line are one-based; page 0 and negative numbers are
// rejected.
func ParsePages(spec string) ([]int, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return nil, nil
	}
	seen := make(map[int]struct{})
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, errors.New("invalid --pages value: empty range")
		}
		first, last, isRange := strings.Cut(part, "-")
		start, err := parsePageNumber(strings.TrimSpace(first))
		if err != nil {
			return nil, err
		}
		end := start
		if isRange {
			end, err = parsePageNumber(strings.TrimSpace(last))
			if err != nil {
				return nil, err
			}
			if end < start {
				return nil, fmt.Errorf("invalid --pages value %q: range end is before its start", part)
			}
		}
		if end-start+1 > MaxDocumentPages {
			return nil, fmt.Errorf("invalid --pages value %q: more than %d pages requested", part, MaxDocumentPages)
		}
		for page := start; page <= end; page++ {
			seen[page-1] = struct{}{}
		}
	}
	pages := make([]int, 0, len(seen))
	for page := range seen {
		pages = append(pages, page)
	}
	sort.Ints(pages)
	return pages, nil
}

func parsePageNumber(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid --pages value %q: want page numbers like 1-4,6-7", s)
	}
	if n < 1 {
		return 0, fmt.Errorf("invalid --pages value %q: page numbers start at 1", s)
	}
	return n, nil
}

// InputKind tells the API which document chunk to build.
type InputKind uint8

const (
	InputDocument InputKind = iota // document_url chunk (PDF, Office, EPUB, ...)
	InputImage                     // image_url chunk (PNG, JPEG, WEBP)
)

// Input is a local file encoded for the OCR request.
type Input struct {
	Filename string
	MIME     string
	Kind     InputKind
	// DataURL is a base64 data URL ready to be sent as document_url/image_url.
	DataURL string
	Bytes   int64
}

// OCRRequest is everything the Mistral adapter needs to call POST /v1/ocr.
type OCRRequest struct {
	Model         string
	Input         Input
	Pages         []int // zero-based
	IncludeBlocks bool
	Confidence    ConfidenceLevel
	Extraction    Extraction
}
