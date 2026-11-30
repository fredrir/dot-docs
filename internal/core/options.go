package core

import (
	"errors"
	"fmt"

	"sort"
	"strconv"
	"strings"
)

type Format uint8

const (
	FormatInlineMarkdown Format = iota
	FormatStandaloneMarkdown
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

func (f Format) Extension() string {
	if f == FormatStandaloneHTML {
		return ".html"
	}
	return ".md"
}

type Extraction uint8

const (
	ExtractImages Extraction = 1 << iota
	ExtractHeaders
	ExtractFooters

	DefaultExtraction = ExtractImages
)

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

type InputKind uint8

const (
	InputDocument InputKind = iota
	InputImage
)

type Input struct {
	Filename string
	MIME     string
	Kind     InputKind
	DataURL string
	Bytes   int64
}

type OCRRequest struct {
	Model         string
	Input         Input
	Pages         []int
	IncludeBlocks bool
	Confidence    ConfidenceLevel
	Extraction    Extraction
}
