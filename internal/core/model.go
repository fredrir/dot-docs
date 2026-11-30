package core

type Document struct {
	Model string
	Pages []Page
	Usage Usage
}

type Usage struct {
	PagesProcessed int
	DocSizeBytes   *int64
}

type Page struct {
	Index      int
	Markdown   string
	Images     []Image
	Blocks     []Block
	Dimensions Dimensions
	Header     string
	Footer     string
	Confidence *PageConfidence
}

type Image struct {
	ID                         string
	TopLeftX, TopLeftY         int
	BottomRightX, BottomRightY int
	ImageBase64                string
	Annotation                 string
}

type Dimensions struct {
	DPI           int
	Height, Width int
}

type Block struct {
	Type    string
	Content string
	BBox
	ImageID string
	TableID string
	Confidence *BlockConfidence
}

type BBox struct {
	TopLeftX, TopLeftY         int
	BottomRightX, BottomRightY int
}

type PageConfidence struct {
	Average *float64
	Minimum *float64
	Words   []WordConfidence
}

type BlockConfidence struct {
	AverageContent *float64
	MinimumContent *float64
	BlockType      *float64
}

type WordConfidence struct {
	Text       string
	Confidence float64
	StartIndex int
}
