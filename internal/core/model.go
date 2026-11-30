// Package core defines the domain models and ports that the CLI, the Mistral
// adapter, the credential store, the renderers and the filesystem adapter all
// agree on. It is deliberately dependency free (standard library only) so that
// every adapter can be replaced or tested in isolation.
package core

// Document is the normalized result of one OCR request.
type Document struct {
	// Model is the concrete model reported by the API (e.g. mistral-ocr-4-1).
	Model string
	Pages []Page
	Usage Usage
}

// Usage reports what the request consumed.
type Usage struct {
	PagesProcessed int
	DocSizeBytes   *int64
}

// Page is one OCR'ed page. Markdown is the page content exactly as returned by
// the API; every other field carries data that the API moved out of it.
type Page struct {
	// Index is the zero-based page index returned by the API.
	Index      int
	Markdown   string
	Images     []Image
	Blocks     []Block
	Dimensions Dimensions
	Header     string
	Footer     string
	Confidence *PageConfidence
}

// Image is an image extracted from a page. ImageBase64 is empty unless the
// request asked for image payloads; the API may return it as plain base64 or as
// a base64 data URL.
type Image struct {
	ID                         string
	TopLeftX, TopLeftY         int
	BottomRightX, BottomRightY int
	ImageBase64                string
	Annotation                 string
}

// Dimensions describes the rendered page size the bounding boxes refer to.
type Dimensions struct {
	DPI           int
	Height, Width int
}

// Block is a paragraph-level content block with its bounding box.
type Block struct {
	Type    string
	Content string
	BBox
	// ImageID or TableID reference Page.Images / Page.Tables entries.
	ImageID string
	TableID string
	// Confidence is populated only for ConfidenceBlock.
	Confidence *BlockConfidence
}

// BBox is a rectangle in page pixel coordinates.
type BBox struct {
	TopLeftX, TopLeftY         int
	BottomRightX, BottomRightY int
}

// PageConfidence holds page-level scores and, depending on the requested
// granularity, the word-level scores. Block-level scores live on Block.
type PageConfidence struct {
	Average *float64
	Minimum *float64
	Words   []WordConfidence
}

// BlockConfidence holds the per-block signals returned by the API. Individual
// values are nil when the block could not be scored for that signal.
type BlockConfidence struct {
	AverageContent *float64
	MinimumContent *float64
	BlockType      *float64
}

// WordConfidence is one scored word. StartIndex is its byte offset in the
// page markdown.
type WordConfidence struct {
	Text       string
	Confidence float64
	StartIndex int
}
