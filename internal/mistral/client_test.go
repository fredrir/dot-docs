package mistral

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// capturedRequest is a request received by a stub server.
type capturedRequest struct {
	method string
	path   string
	header http.Header
	body   []byte
	fields map[string]json.RawMessage
}

// stubServer starts a hermetic HTTP server that answers every request with
// handler. It returns a client pointed at the server and an accessor for the
// last captured request.
func stubServer(t *testing.T, handler http.HandlerFunc) (*Client, func() *capturedRequest) {
	t.Helper()

	var (
		mu       sync.Mutex
		captured *capturedRequest
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		fields := make(map[string]json.RawMessage)
		if len(body) > 0 {
			if err := json.Unmarshal(body, &fields); err != nil {
				t.Errorf("decode request body %s: %v", body, err)
			}
		}
		mu.Lock()
		captured = &capturedRequest{
			method: r.Method,
			path:   r.URL.Path,
			header: r.Header.Clone(),
			body:   body,
			fields: fields,
		}
		mu.Unlock()
		handler(w, r)
	}))
	t.Cleanup(server.Close)

	client := NewClient(server.URL + "/")
	return client, func() *capturedRequest {
		mu.Lock()
		defer mu.Unlock()
		return captured
	}
}

// jsonResponse answers with one fixed JSON body.
func jsonResponse(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// requireField returns a top-level JSON field of the captured request body.
func (r *capturedRequest) requireField(t *testing.T, key string) json.RawMessage {
	t.Helper()
	value, ok := r.fields[key]
	if !ok {
		t.Fatalf("%s %s body has no %q field: %s", r.method, r.path, key, r.body)
	}
	return value
}

// hasField reports whether the captured request body carries key.
func (r *capturedRequest) hasField(key string) bool {
	_, ok := r.fields[key]
	return ok
}

// mustDecode decodes raw JSON into T.
func mustDecode[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode %s: %v", raw, err)
	}
	return value
}

// documentInput is a PDF encoded as the core layer would send it.
func documentInput() core.Input {
	return core.Input{
		Filename: "report.pdf",
		MIME:     "application/pdf",
		Kind:     core.InputDocument,
		DataURL:  "data:application/pdf;base64,QUJD",
	}
}

// imageInput is a PNG encoded as the core layer would send it.
func imageInput() core.Input {
	return core.Input{
		Filename: "scan.png",
		MIME:     "image/png",
		Kind:     core.InputImage,
		DataURL:  "data:image/png;base64,AAAA",
	}
}

func TestNewClient(t *testing.T) {
	client := NewClient("https://api.mistral.ai/")
	if client.baseURL != "https://api.mistral.ai" {
		t.Errorf("baseURL = %q, want trailing slash trimmed", client.baseURL)
	}
	if client.http.Timeout != 10*time.Minute {
		t.Errorf("timeout = %s, want 10m", client.http.Timeout)
	}
	if client.maxResponseBytes != 256<<20 {
		t.Errorf("maxResponseBytes = %d, want 256 MiB", client.maxResponseBytes)
	}
}

func TestVerifyKey(t *testing.T) {
	client, last := stubServer(t, jsonResponse(http.StatusOK, `{"object":"list","data":[]}`))

	if err := client.VerifyKey(context.Background(), "secret"); err != nil {
		t.Fatalf("VerifyKey: %v", err)
	}

	request := last()
	if request.method != http.MethodGet {
		t.Errorf("method = %s, want GET", request.method)
	}
	if request.path != "/v1/models" {
		t.Errorf("path = %s, want /v1/models", request.path)
	}
	if got := request.header.Get("Authorization"); got != "Bearer secret" {
		t.Errorf("Authorization = %q, want bearer token", got)
	}
	if got, want := request.header.Get("User-Agent"), config.Name+"/"+config.Version; got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}
	if got := request.header.Get("Content-Type"); got != "" {
		t.Errorf("Content-Type = %q, want no content type on a bodyless GET", got)
	}
	if len(request.body) != 0 {
		t.Errorf("body = %s, want empty", request.body)
	}
}

func TestVerifyKeyRejectsInvalidKey(t *testing.T) {
	client, _ := stubServer(t, jsonResponse(http.StatusUnauthorized, `{"detail":"Invalid API Key"}`))

	err := client.VerifyKey(context.Background(), "wrong")
	if !errors.Is(err, core.ErrInvalidAPIKey) {
		t.Fatalf("VerifyKey error = %v, want it to wrap core.ErrInvalidAPIKey", err)
	}
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("VerifyKey error = %#v, want *Error with status 401", err)
	}
}

func TestProcessRespectsContext(t *testing.T) {
	client, _ := stubServer(t, jsonResponse(http.StatusOK, `{"pages":[{"index":0}],"model":"m"}`))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.Process(ctx, "secret", core.OCRRequest{Model: "m", Input: documentInput()})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Process error = %v, want it to wrap context.Canceled", err)
	}
}

func TestProcessNetworkErrorWrapped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	url := server.URL
	server.Close()

	client := NewClient(url)
	_, err := client.Process(context.Background(), "secret", core.OCRRequest{Model: "m", Input: documentInput()})
	if err == nil {
		t.Fatal("Process succeeded against a closed server")
	}
	if !strings.Contains(err.Error(), "/v1/ocr") {
		t.Errorf("Process error = %q, want it to mention the OCR endpoint", err)
	}
}

func TestVerifyKeyResponseCap(t *testing.T) {
	client, _ := stubServer(t, jsonResponse(http.StatusOK, `{"object":"list","data":[]}`))
	client.maxResponseBytes = 8

	err := client.VerifyKey(context.Background(), "secret")
	if err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("VerifyKey error = %v, want a response size cap error", err)
	}
}
