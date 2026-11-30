// Package mistral adapts the Mistral OCR REST API to the core ports. It owns
// the HTTP transport, the wire structs and the error mapping, and nothing else.
package mistral

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

const (
	// defaultMaxResponseBytes caps a response body. OCR responses can embed
	// base64 page images, so the cap is deliberately generous.
	defaultMaxResponseBytes = int64(256 << 20) // 256 MiB
	// requestTimeout bounds one HTTP call. OCR of a large document can take
	// minutes, so the limit is far above the usual API latency.
	requestTimeout = 10 * time.Minute
)

// Client is an HTTP client for the Mistral API. It implements core.OCRClient
// and core.KeyVerifier.
type Client struct {
	baseURL          string
	http             *http.Client
	maxResponseBytes int64
}

var (
	_ core.OCRClient   = (*Client)(nil)
	_ core.KeyVerifier = (*Client)(nil)
)

// NewClient returns a client for baseURL, for example https://api.mistral.ai.
// A trailing slash is accepted.
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:          strings.TrimRight(baseURL, "/"),
		http:             &http.Client{Timeout: requestTimeout},
		maxResponseBytes: defaultMaxResponseBytes,
	}
}

// VerifyKey reports whether the API accepts apiKey. It calls GET /v1/models,
// which does not consume OCR pages, and returns an *Error for API rejections.
func (c *Client) VerifyKey(ctx context.Context, apiKey string) error {
	return c.do(ctx, apiKey, http.MethodGet, "/v1/models", nil, nil)
}

// do sends one JSON request and decodes the response body into out. out may be
// nil when the response payload is irrelevant. Non-2xx responses become
// *Error values; transport, encoding and decoding failures are wrapped with
// the call they belong to.
func (c *Client) do(ctx context.Context, apiKey, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		payload, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("encode %s request: %w", path, err)
		}
		body = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("build %s request: %w", path, err)
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", config.Name+"/"+config.Version)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("call %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := readBody(resp.Body, c.maxResponseBytes)
	if err != nil {
		return fmt.Errorf("read %s response: %w", path, err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode > 299 {
		return newAPIError(resp, raw)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode %s response: %w", path, err)
	}
	return nil
}

// readBody reads at most limit bytes and reports a clear error when the body
// is larger, so a broken or hostile response cannot exhaust memory.
func readBody(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("body exceeds %d MiB cap", limit>>20)
	}
	return data, nil
}
