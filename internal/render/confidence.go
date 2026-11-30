package render

import (
	"encoding/json"
	"fmt"

	"github.com/fredrir/mistral-cli/internal/core"
)

// confidenceReport is the on disk confidence sidecar. The struct field order is
// also the JSON key order, keeping the file deterministic.
type confidenceReport struct {
	Model       string           `json:"model"`
	Granularity string           `json:"granularity"`
	Pages       []pageConfidence `json:"pages"`
}

// pageConfidence holds the scores of one page. Empty slices and nil pointers
// are omitted.
type pageConfidence struct {
	Page    int               `json:"page"`
	Average *float64          `json:"average,omitempty"`
	Minimum *float64          `json:"minimum,omitempty"`
	Words   []wordConfidence  `json:"words,omitempty"`
	Blocks  []blockConfidence `json:"blocks,omitempty"`
}

// wordConfidence is one scored word.
type wordConfidence struct {
	Text       string  `json:"text,omitempty"`
	Confidence float64 `json:"confidence"`
	StartIndex int     `json:"start_index"`
}

// blockConfidence mirrors the per block signals of core.BlockConfidence.
type blockConfidence struct {
	Type      string   `json:"type,omitempty"`
	Content   string   `json:"content,omitempty"`
	Average   *float64 `json:"average,omitempty"`
	Minimum   *float64 `json:"minimum,omitempty"`
	BlockType *float64 `json:"block_type,omitempty"`
}

// confidenceJSON encodes the sidecar requested through opts.Confidence. It
// returns nil when scores were not requested.
func confidenceJSON(doc *core.Document, opts core.RenderOptions) ([]byte, error) {
	if opts.Confidence == core.ConfidenceNone {
		return nil, nil
	}
	report := confidenceReport{
		Model:       reportModel(doc, opts),
		Granularity: opts.Confidence.String(),
		Pages:       make([]pageConfidence, 0, len(doc.Pages)),
	}
	numbers := pageNumbers(doc)
	for i := range doc.Pages {
		page, ok := confidenceForPage(&doc.Pages[i], numbers[i], opts.Confidence)
		if ok {
			report.Pages = append(report.Pages, page)
		}
	}
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode confidence scores: %w", err)
	}
	return data, nil
}

// confidenceForPage converts one page, reporting false when the page carries no
// scores at the requested granularity.
func confidenceForPage(page *core.Page, number int, level core.ConfidenceLevel) (pageConfidence, bool) {
	relevant := false
	if page.Confidence != nil {
		relevant = page.Confidence.Average != nil || page.Confidence.Minimum != nil
		if level == core.ConfidenceWord && len(page.Confidence.Words) > 0 {
			relevant = true
		}
	}
	if !relevant && level == core.ConfidenceBlock {
		for i := range page.Blocks {
			if page.Blocks[i].Confidence != nil {
				relevant = true
				break
			}
		}
	}
	if !relevant {
		return pageConfidence{}, false
	}

	out := pageConfidence{Page: number}
	if page.Confidence != nil {
		out.Average = page.Confidence.Average
		out.Minimum = page.Confidence.Minimum
		if level == core.ConfidenceWord {
			for _, word := range page.Confidence.Words {
				out.Words = append(out.Words, wordConfidence{
					Text:       word.Text,
					Confidence: word.Confidence,
					StartIndex: word.StartIndex,
				})
			}
		}
	}
	if level == core.ConfidenceBlock {
		for i := range page.Blocks {
			block := &page.Blocks[i]
			if block.Confidence == nil {
				continue
			}
			out.Blocks = append(out.Blocks, blockConfidence{
				Type:      block.Type,
				Content:   block.Content,
				Average:   block.Confidence.AverageContent,
				Minimum:   block.Confidence.MinimumContent,
				BlockType: block.Confidence.BlockType,
			})
		}
	}
	return out, true
}
