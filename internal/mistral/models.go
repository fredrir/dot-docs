package mistral

import "github.com/fredrir/mistral-cli/internal/core"

// ocrAPIRequest is the JSON body of POST /v1/ocr. False values for fields whose
// API default is false are omitted; include_blocks is always sent because its
// API default is true.
type ocrAPIRequest struct {
	Model                       string        `json:"model"`
	Document                    documentChunk `json:"document"`
	Pages                       []int         `json:"pages,omitempty"`
	IncludeBlocks               bool          `json:"include_blocks"`
	IncludeImageBase64          bool          `json:"include_image_base64,omitempty"`
	ExtractHeader               bool          `json:"extract_header,omitempty"`
	ExtractFooter               bool          `json:"extract_footer,omitempty"`
	ConfidenceScoresGranularity string        `json:"confidence_scores_granularity,omitempty"`
}

// documentChunk is either a document_url or an image_url chunk. The API accepts
// the image URL as a plain string inside image_url.
type documentChunk struct {
	Type         string `json:"type"`
	DocumentURL  string `json:"document_url,omitempty"`
	DocumentName string `json:"document_name,omitempty"`
	ImageURL     string `json:"image_url,omitempty"`
}

// newOCRAPIRequest maps the core request onto the wire format.
func newOCRAPIRequest(req core.OCRRequest) ocrAPIRequest {
	body := ocrAPIRequest{
		Model:                       req.Model,
		Pages:                       req.Pages,
		IncludeBlocks:               req.IncludeBlocks,
		IncludeImageBase64:          req.Extraction.Has(core.ExtractImages),
		ExtractHeader:               req.Extraction.Has(core.ExtractHeaders),
		ExtractFooter:               req.Extraction.Has(core.ExtractFooters),
		ConfidenceScoresGranularity: confidenceGranularity(req.Confidence),
	}
	if req.Input.Kind == core.InputImage {
		body.Document = documentChunk{Type: "image_url", ImageURL: req.Input.DataURL}
	} else {
		body.Document = documentChunk{
			Type:         "document_url",
			DocumentURL:  req.Input.DataURL,
			DocumentName: req.Input.Filename,
		}
	}
	return body
}

// confidenceGranularity is the API value for a confidence level, empty for
// ConfidenceNone so the field is omitted.
func confidenceGranularity(level core.ConfidenceLevel) string {
	switch level {
	case core.ConfidencePage:
		return "page"
	case core.ConfidenceBlock:
		return "block"
	case core.ConfidenceWord:
		return "word"
	default:
		return ""
	}
}

// ocrAPIResponse is the body of a successful POST /v1/ocr.
type ocrAPIResponse struct {
	Pages     []ocrAPIPage `json:"pages"`
	Model     string       `json:"model"`
	UsageInfo *ocrAPIUsage `json:"usage_info"`
}

// ocrAPIPage is one page of the OCR response.
type ocrAPIPage struct {
	Index            int                   `json:"index"`
	Markdown         string                `json:"markdown"`
	Images           []ocrAPIImage         `json:"images"`
	Dimensions       ocrAPIDimensions      `json:"dimensions"`
	Blocks           []ocrAPIBlock         `json:"blocks"`
	Header           *string               `json:"header"`
	Footer           *string               `json:"footer"`
	ConfidenceScores *ocrAPIPageConfidence `json:"confidence_scores"`
}

// ocrAPIImage is an image extracted from a page.
type ocrAPIImage struct {
	ID              string `json:"id"`
	TopLeftX        int    `json:"top_left_x"`
	TopLeftY        int    `json:"top_left_y"`
	BottomRightX    int    `json:"bottom_right_x"`
	BottomRightY    int    `json:"bottom_right_y"`
	ImageBase64     string `json:"image_base64"`
	ImageAnnotation string `json:"image_annotation"`
}

// ocrAPIDimensions is the rendered page size.
type ocrAPIDimensions struct {
	DPI    int `json:"dpi"`
	Height int `json:"height"`
	Width  int `json:"width"`
}

// ocrAPIBlock is a paragraph-level block. Image and table blocks carry the id
// of the entry they reference.
type ocrAPIBlock struct {
	Type             string                 `json:"type"`
	Content          string                 `json:"content"`
	TopLeftX         int                    `json:"top_left_x"`
	TopLeftY         int                    `json:"top_left_y"`
	BottomRightX     int                    `json:"bottom_right_x"`
	BottomRightY     int                    `json:"bottom_right_y"`
	ImageID          string                 `json:"image_id"`
	TableID          string                 `json:"table_id"`
	ConfidenceScores *ocrAPIBlockConfidence `json:"confidence_scores"`
}

// ocrAPIPageConfidence is the page-level confidence block.
type ocrAPIPageConfidence struct {
	Average *float64               `json:"average_page_confidence_score"`
	Minimum *float64               `json:"minimum_page_confidence_score"`
	Words   []ocrAPIWordConfidence `json:"word_confidence_scores"`
}

// ocrAPIBlockConfidence is the per-block confidence block.
type ocrAPIBlockConfidence struct {
	AverageContent *float64 `json:"average_content_confidence_score"`
	MinimumContent *float64 `json:"minimum_content_confidence_score"`
	BlockType      *float64 `json:"block_type_confidence_score"`
}

// ocrAPIWordConfidence is one scored word in the page markdown.
type ocrAPIWordConfidence struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence"`
	StartIndex int     `json:"start_index"`
}

// ocrAPIUsage is what the request consumed.
type ocrAPIUsage struct {
	PagesProcessed int    `json:"pages_processed"`
	DocSizeBytes   *int64 `json:"doc_size_bytes"`
}

// document normalizes the wire response into the core model.
func (r ocrAPIResponse) document() *core.Document {
	doc := &core.Document{Model: r.Model, Pages: make([]core.Page, 0, len(r.Pages))}
	for _, page := range r.Pages {
		doc.Pages = append(doc.Pages, page.page())
	}
	if r.UsageInfo != nil {
		doc.Usage.PagesProcessed = r.UsageInfo.PagesProcessed
		doc.Usage.DocSizeBytes = r.UsageInfo.DocSizeBytes
	}
	return doc
}

// page normalizes one page.
func (p ocrAPIPage) page() core.Page {
	page := core.Page{
		Index:    p.Index,
		Markdown: p.Markdown,
		Header:   stringValue(p.Header),
		Footer:   stringValue(p.Footer),
		Dimensions: core.Dimensions{
			DPI:    p.Dimensions.DPI,
			Height: p.Dimensions.Height,
			Width:  p.Dimensions.Width,
		},
	}
	for _, image := range p.Images {
		page.Images = append(page.Images, core.Image{
			ID:           image.ID,
			TopLeftX:     image.TopLeftX,
			TopLeftY:     image.TopLeftY,
			BottomRightX: image.BottomRightX,
			BottomRightY: image.BottomRightY,
			ImageBase64:  image.ImageBase64,
			Annotation:   image.ImageAnnotation,
		})
	}
	for _, block := range p.Blocks {
		page.Blocks = append(page.Blocks, core.Block{
			Type:    block.Type,
			Content: block.Content,
			BBox: core.BBox{
				TopLeftX:     block.TopLeftX,
				TopLeftY:     block.TopLeftY,
				BottomRightX: block.BottomRightX,
				BottomRightY: block.BottomRightY,
			},
			ImageID:    block.ImageID,
			TableID:    block.TableID,
			Confidence: block.confidence(),
		})
	}
	if p.ConfidenceScores != nil {
		page.Confidence = p.ConfidenceScores.confidence()
	}
	return page
}

// confidence normalizes a block confidence block, nil when the API sent none.
func (b ocrAPIBlock) confidence() *core.BlockConfidence {
	if b.ConfidenceScores == nil {
		return nil
	}
	return &core.BlockConfidence{
		AverageContent: b.ConfidenceScores.AverageContent,
		MinimumContent: b.ConfidenceScores.MinimumContent,
		BlockType:      b.ConfidenceScores.BlockType,
	}
}

// confidence normalizes page confidence scores and their words.
func (c ocrAPIPageConfidence) confidence() *core.PageConfidence {
	confidence := &core.PageConfidence{Average: c.Average, Minimum: c.Minimum}
	for _, word := range c.Words {
		confidence.Words = append(confidence.Words, core.WordConfidence{
			Text:       word.Text,
			Confidence: word.Confidence,
			StartIndex: word.StartIndex,
		})
	}
	return confidence
}

// stringValue dereferences an optional API string, mapping null to "".
func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
