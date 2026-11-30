package mistral

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// okResponse is the smallest successful OCR response.
const okResponse = `{"pages":[{"index":0,"markdown":"ok"}],"model":"mistral-ocr-4-1"}`

func TestProcessDocumentRequest(t *testing.T) {
	client, last := stubServer(t, jsonResponse(http.StatusOK, okResponse))
	input := documentInput()

	doc, err := client.Process(context.Background(), "secret", core.OCRRequest{
		Model:         "mistral-ocr-4-1",
		Input:         input,
		Pages:         []int{0, 2, 5},
		IncludeBlocks: true,
		Confidence:    core.ConfidenceWord,
		Extraction:    core.ExtractImages | core.ExtractHeaders | core.ExtractFooters,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if doc.Model != "mistral-ocr-4-1" {
		t.Errorf("document model = %q, want the API model", doc.Model)
	}

	request := last()
	if request.method != http.MethodPost || request.path != "/v1/ocr" {
		t.Fatalf("request = %s %s, want POST /v1/ocr", request.method, request.path)
	}
	if got := request.header.Get("Authorization"); got != "Bearer secret" {
		t.Errorf("Authorization = %q, want bearer token", got)
	}
	if got := request.header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got, want := request.header.Get("User-Agent"), config.Name+"/"+config.Version; got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}

	if got := mustDecode[string](t, request.requireField(t, "model")); got != "mistral-ocr-4-1" {
		t.Errorf("model = %q, want mistral-ocr-4-1", got)
	}
	chunk := mustDecode[map[string]json.RawMessage](t, request.requireField(t, "document"))
	if got := chunkString(t, chunk, "type"); got != "document_url" {
		t.Errorf("document.type = %q, want document_url", got)
	}
	if got := chunkString(t, chunk, "document_url"); got != input.DataURL {
		t.Errorf("document.document_url = %q, want the input data URL", got)
	}
	if got := chunkString(t, chunk, "document_name"); got != input.Filename {
		t.Errorf("document.document_name = %q, want %q", got, input.Filename)
	}
	if _, ok := chunk["image_url"]; ok {
		t.Errorf("document chunk carries image_url: %s", request.body)
	}

	if got := mustDecode[[]int](t, request.requireField(t, "pages")); !slices.Equal(got, []int{0, 2, 5}) {
		t.Errorf("pages = %v, want [0 2 5]", got)
	}
	for _, key := range []string{"include_blocks", "include_image_base64", "extract_header", "extract_footer"} {
		if got := mustDecode[bool](t, request.requireField(t, key)); !got {
			t.Errorf("%s = false, want true", key)
		}
	}
	if got := mustDecode[string](t, request.requireField(t, "confidence_scores_granularity")); got != "word" {
		t.Errorf("confidence_scores_granularity = %q, want word", got)
	}
}

func TestProcessImageRequest(t *testing.T) {
	client, last := stubServer(t, jsonResponse(http.StatusOK, okResponse))
	input := imageInput()

	if _, err := client.Process(context.Background(), "secret", core.OCRRequest{
		Model: "mistral-ocr-4-1",
		Input: input,
	}); err != nil {
		t.Fatalf("Process: %v", err)
	}

	request := last()
	chunk := mustDecode[map[string]json.RawMessage](t, request.requireField(t, "document"))
	if got := chunkString(t, chunk, "type"); got != "image_url" {
		t.Errorf("document.type = %q, want image_url", got)
	}
	// The API documents the string form: {"type":"image_url","image_url":"data:..."}.
	if got := chunkString(t, chunk, "image_url"); got != input.DataURL {
		t.Errorf("document.image_url = %q, want the input data URL as a string", got)
	}
	for _, key := range []string{"document_url", "document_name"} {
		if _, ok := chunk[key]; ok {
			t.Errorf("image chunk carries %q: %s", key, request.body)
		}
	}

	if got := mustDecode[bool](t, request.requireField(t, "include_blocks")); got {
		t.Errorf("include_blocks = true, want an explicit false")
	}
	for _, key := range []string{
		"pages",
		"include_image_base64",
		"extract_header",
		"extract_footer",
		"confidence_scores_granularity",
	} {
		if request.hasField(key) {
			t.Errorf("request body has %q but should omit it: %s", key, request.body)
		}
	}
}

func TestProcessIncludeImageBase64(t *testing.T) {
	for _, tt := range []struct {
		name       string
		extraction core.Extraction
		want       bool
	}{
		{"default", 0, false},
		{"images", core.ExtractImages, true},
		{"headers only", core.ExtractHeaders | core.ExtractFooters, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, last := stubServer(t, jsonResponse(http.StatusOK, okResponse))
			if _, err := client.Process(context.Background(), "secret", core.OCRRequest{
				Model:      "m",
				Input:      documentInput(),
				Extraction: tt.extraction,
			}); err != nil {
				t.Fatalf("Process: %v", err)
			}
			raw, ok := last().fields["include_image_base64"]
			if !tt.want {
				if ok {
					t.Errorf("include_image_base64 present with extraction %q, want it omitted", tt.extraction)
				}
				return
			}
			if !ok {
				t.Fatalf("include_image_base64 missing with extraction %q", tt.extraction)
			}
			if got := mustDecode[bool](t, raw); !got {
				t.Errorf("include_image_base64 = false, want true")
			}
		})
	}
}

func TestProcessConfidenceGranularity(t *testing.T) {
	for _, tt := range []struct {
		level core.ConfidenceLevel
		want  string
	}{
		{core.ConfidenceNone, ""},
		{core.ConfidencePage, "page"},
		{core.ConfidenceBlock, "block"},
		{core.ConfidenceWord, "word"},
	} {
		t.Run(tt.level.String(), func(t *testing.T) {
			client, last := stubServer(t, jsonResponse(http.StatusOK, okResponse))
			if _, err := client.Process(context.Background(), "secret", core.OCRRequest{
				Model:      "m",
				Input:      documentInput(),
				Confidence: tt.level,
			}); err != nil {
				t.Fatalf("Process: %v", err)
			}
			raw, ok := last().fields["confidence_scores_granularity"]
			if tt.want == "" {
				if ok {
					t.Errorf("confidence_scores_granularity present for none: %s", raw)
				}
				return
			}
			if !ok {
				t.Fatal("confidence_scores_granularity missing")
			}
			if got := mustDecode[string](t, raw); got != tt.want {
				t.Errorf("confidence_scores_granularity = %q, want %q", got, tt.want)
			}
		})
	}
}

const fullResponse = `{
  "pages": [
    {
      "index": 0,
      "markdown": "# Title\n\nBody",
      "images": [
        {
          "id": "img-0.jpeg",
          "top_left_x": 10,
          "top_left_y": 20,
          "bottom_right_x": 110,
          "bottom_right_y": 220,
          "image_base64": "aGVsbG8=",
          "image_annotation": "A chart"
        }
      ],
      "dimensions": {"dpi": 200, "height": 2200, "width": 1700},
      "blocks": [
        {
          "type": "text",
          "content": "Body",
          "top_left_x": 1,
          "top_left_y": 2,
          "bottom_right_x": 3,
          "bottom_right_y": 4,
          "confidence_scores": {
            "average_content_confidence_score": 0.94,
            "minimum_content_confidence_score": 0.81,
            "block_type_confidence_score": 0.99
          }
        },
        {
          "type": "image",
          "content": "",
          "top_left_x": 10,
          "top_left_y": 20,
          "bottom_right_x": 110,
          "bottom_right_y": 220,
          "image_id": "img-0.jpeg"
        },
        {
          "type": "table",
          "content": "| a | b |",
          "top_left_x": 5,
          "top_left_y": 6,
          "bottom_right_x": 7,
          "bottom_right_y": 8,
          "table_id": "tbl-0"
        }
      ],
      "header": "Report header",
      "footer": "",
      "confidence_scores": {
        "average_page_confidence_score": 0.97,
        "minimum_page_confidence_score": 0.55,
        "word_confidence_scores": [
          {"text": "Title", "confidence": 0.99, "start_index": 2},
          {"text": "Body", "confidence": 0.91, "start_index": 11}
        ]
      }
    },
    {
      "index": 4,
      "markdown": "Second page",
      "dimensions": {},
      "header": null
    }
  ],
  "model": "mistral-ocr-4-1",
  "usage_info": {"pages_processed": 2, "doc_size_bytes": 123456}
}`

func TestProcessNormalizesResponse(t *testing.T) {
	client, _ := stubServer(t, jsonResponse(http.StatusOK, fullResponse))

	doc, err := client.Process(context.Background(), "secret", core.OCRRequest{
		Model:         "mistral-ocr-4-1",
		Input:         documentInput(),
		IncludeBlocks: true,
		Confidence:    core.ConfidenceWord,
		Extraction:    core.ExtractImages | core.ExtractHeaders | core.ExtractFooters,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}

	docSize := int64(123456)
	want := &core.Document{
		Model: "mistral-ocr-4-1",
		Pages: []core.Page{
			{
				Index:    0,
				Markdown: "# Title\n\nBody",
				Images: []core.Image{{
					ID:           "img-0.jpeg",
					TopLeftX:     10,
					TopLeftY:     20,
					BottomRightX: 110,
					BottomRightY: 220,
					ImageBase64:  "aGVsbG8=",
					Annotation:   "A chart",
				}},
				Dimensions: core.Dimensions{DPI: 200, Height: 2200, Width: 1700},
				Blocks: []core.Block{
					{
						Type:    "text",
						Content: "Body",
						BBox:    core.BBox{TopLeftX: 1, TopLeftY: 2, BottomRightX: 3, BottomRightY: 4},
						Confidence: &core.BlockConfidence{
							AverageContent: ptrFloat(0.94),
							MinimumContent: ptrFloat(0.81),
							BlockType:      ptrFloat(0.99),
						},
					},
					{
						Type:    "image",
						BBox:    core.BBox{TopLeftX: 10, TopLeftY: 20, BottomRightX: 110, BottomRightY: 220},
						ImageID: "img-0.jpeg",
					},
					{
						Type:    "table",
						Content: "| a | b |",
						BBox:    core.BBox{TopLeftX: 5, TopLeftY: 6, BottomRightX: 7, BottomRightY: 8},
						TableID: "tbl-0",
					},
				},
				Header: "Report header",
				Footer: "",
				Confidence: &core.PageConfidence{
					Average: ptrFloat(0.97),
					Minimum: ptrFloat(0.55),
					Words: []core.WordConfidence{
						{Text: "Title", Confidence: 0.99, StartIndex: 2},
						{Text: "Body", Confidence: 0.91, StartIndex: 11},
					},
				},
			},
			{
				Index:    4,
				Markdown: "Second page",
				Header:   "",
				Footer:   "",
			},
		},
		Usage: core.Usage{PagesProcessed: 2, DocSizeBytes: &docSize},
	}
	if !reflect.DeepEqual(doc, want) {
		t.Errorf("document mismatch\n got: %#v\nwant: %#v", doc, want)
	}
}

func TestProcessZeroPages(t *testing.T) {
	for name, body := range map[string]string{
		"empty array": `{"pages":[],"model":"m"}`,
		"null array":  `{"pages":null,"model":"m"}`,
		"missing":     `{"model":"m"}`,
		"null body":   `null`,
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := stubServer(t, jsonResponse(http.StatusOK, body))
			_, err := client.Process(context.Background(), "secret", core.OCRRequest{
				Model: "m",
				Input: documentInput(),
			})
			if err == nil || !strings.Contains(err.Error(), "no pages") {
				t.Fatalf("Process error = %v, want a no-pages error", err)
			}
		})
	}
}

func TestProcessInvalidAPIKey(t *testing.T) {
	client, _ := stubServer(t, jsonResponse(http.StatusUnauthorized, `{"detail":"Invalid API Key"}`))

	_, err := client.Process(context.Background(), "wrong", core.OCRRequest{Model: "m", Input: documentInput()})
	if !errors.Is(err, core.ErrInvalidAPIKey) {
		t.Fatalf("Process error = %v, want it to wrap core.ErrInvalidAPIKey", err)
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("Process error = %#v, want *Error", err)
	}
	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", apiErr.StatusCode)
	}
	if apiErr.Message != "Invalid API Key" {
		t.Errorf("Message = %q, want Invalid API Key", apiErr.Message)
	}
	for _, want := range []string{"401", "Invalid API Key"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Error() = %q, want it to contain %q", err, want)
		}
	}
}

func TestProcessValidationError(t *testing.T) {
	details := `[
		{"loc":["body","pages",1],"msg":"Input should be a valid integer","type":"int_parsing"},
		{"loc":["body","model"],"msg":"Field required","type":"missing"}
	]`

	t.Run("detail only", func(t *testing.T) {
		client, _ := stubServer(t, jsonResponse(http.StatusUnprocessableEntity, `{"detail":`+details+`}`))

		_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
		var apiErr *Error
		if !errors.As(err, &apiErr) {
			t.Fatalf("Process error = %#v, want *Error", err)
		}
		if apiErr.StatusCode != http.StatusUnprocessableEntity {
			t.Errorf("StatusCode = %d, want 422", apiErr.StatusCode)
		}
		for _, want := range []string{
			"body.pages.1: Input should be a valid integer",
			"body.model: Field required",
			"422",
		} {
			if !strings.Contains(apiErr.Error(), want) {
				t.Errorf("Error() = %q, want it to contain %q", apiErr, want)
			}
		}
	})

	t.Run("message and detail", func(t *testing.T) {
		body := `{"message":"Invalid request","type":"invalid_request_error","code":422,"detail":` + details + `}`
		client, _ := stubServer(t, jsonResponse(http.StatusUnprocessableEntity, body))

		_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
		var apiErr *Error
		if !errors.As(err, &apiErr) {
			t.Fatalf("Process error = %#v, want *Error", err)
		}
		if apiErr.Type != "invalid_request_error" {
			t.Errorf("Type = %q, want invalid_request_error", apiErr.Type)
		}
		if apiErr.Code != "422" {
			t.Errorf("Code = %q, want numeric code stringified to \"422\"", apiErr.Code)
		}
		for _, want := range []string{"Invalid request", "body.pages.1: Input should be a valid integer", "type invalid_request_error"} {
			if !strings.Contains(apiErr.Error(), want) {
				t.Errorf("Error() = %q, want it to contain %q", apiErr, want)
			}
		}
	})
}

func TestProcessRateLimited(t *testing.T) {
	client, _ := stubServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "12")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"message":"Rate limit exceeded","type":"rate_limited"}`)
	})

	_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("Process error = %#v, want *Error", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests {
		t.Errorf("StatusCode = %d, want 429", apiErr.StatusCode)
	}
	if apiErr.RetryAfter != 12*time.Second {
		t.Errorf("RetryAfter = %s, want 12s", apiErr.RetryAfter)
	}
	for _, want := range []string{"429", "Rate limit exceeded", "retry after 12s"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Error() = %q, want it to contain %q", err, want)
		}
	}
}

func TestProcessServerError(t *testing.T) {
	t.Run("json body", func(t *testing.T) {
		client, _ := stubServer(t, jsonResponse(http.StatusInternalServerError,
			`{"message":"internal error","type":"internal_server_error"}`))

		_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
		var apiErr *Error
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusInternalServerError {
			t.Fatalf("Process error = %#v, want *Error with status 500", err)
		}
		for _, want := range []string{"500", "internal error"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("Error() = %q, want it to contain %q", err, want)
			}
		}
	})

	t.Run("non json body", func(t *testing.T) {
		client, _ := stubServer(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = io.WriteString(w, "<html><body>Bad gateway</body></html>")
		})

		_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
		if err == nil || !strings.Contains(err.Error(), "Bad gateway") {
			t.Fatalf("Process error = %v, want the body excerpt in the message", err)
		}
	})
}

func TestProcessMalformedResponse(t *testing.T) {
	client, _ := stubServer(t, jsonResponse(http.StatusOK, `{"pages": [`))

	_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
	if err == nil || !strings.Contains(err.Error(), "decode /v1/ocr response") {
		t.Fatalf("Process error = %v, want a decode error for the OCR endpoint", err)
	}
}

// chunkString returns one string field of a document chunk.
func chunkString(t *testing.T, chunk map[string]json.RawMessage, key string) string {
	t.Helper()
	raw, ok := chunk[key]
	if !ok {
		t.Fatalf("document chunk has no %q field", key)
	}
	return mustDecode[string](t, raw)
}

// ptrFloat returns a pointer to value.
func ptrFloat(value float64) *float64 { return &value }
