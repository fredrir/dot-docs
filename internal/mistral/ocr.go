package mistral

import (
	"context"
	"errors"
	"net/http"

	"github.com/fredrir/dot-docs/internal/core"
)

func (c *Client) Process(ctx context.Context, apiKey string, req core.OCRRequest) (*core.Document, error) {
	var resp ocrAPIResponse
	if err := c.do(ctx, apiKey, http.MethodPost, "/v1/ocr", newOCRAPIRequest(req), &resp); err != nil {
		return nil, err
	}
	if len(resp.Pages) == 0 {
		return nil, errors.New("mistral: OCR response contains no pages")
	}
	return resp.document(), nil
}
