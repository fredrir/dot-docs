package app

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

type fakeClient struct {
	mu    sync.Mutex
	calls int
	req   core.OCRRequest
	doc   *core.Document
	err   error
}

func (f *fakeClient) Process(_ context.Context, _ string, req core.OCRRequest) (*core.Document, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.req = req
	return f.doc, f.err
}

type fakeCredentials struct {
	key string
	err error
}

func (f fakeCredentials) APIKey(context.Context) (string, error) { return f.key, f.err }

type fakeRenderer struct {
	rendered core.Rendered
	opts     core.RenderOptions
	err      error
}

func (f *fakeRenderer) Render(_ *core.Document, opts core.RenderOptions) (core.Rendered, error) {
	f.opts = opts
	return f.rendered, f.err
}

// fakeStorage is a hermetic in-memory core.Storage.
type fakeStorage struct {
	mu        sync.Mutex
	files     map[string][]byte
	dirs      map[string]bool
	writes    []string
	removed   []string
	failWrite func(path string) error
}

func newFakeStorage() *fakeStorage {
	return &fakeStorage{files: map[string][]byte{}, dirs: map[string]bool{}}
}

func (s *fakeStorage) Exists(path string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.files[path]; ok {
		return true, nil
	}
	return s.dirs[path], nil
}

func (s *fakeStorage) Mkdir(dir string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dirs[dir] = true
	return nil
}

func (s *fakeStorage) WriteAtomic(path string, data []byte, _ fs.FileMode) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failWrite != nil {
		if err := s.failWrite(path); err != nil {
			return err
		}
	}
	if _, ok := s.files[path]; ok {
		return fs.ErrExist
	}
	s.files[path] = append([]byte(nil), data...)
	s.writes = append(s.writes, path)
	return nil
}

func (s *fakeStorage) RemoveAll(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.removed = append(s.removed, path)
	delete(s.files, path)
	delete(s.dirs, path)
	return nil
}

func testDocument() *core.Document {
	return &core.Document{
		Model: "mistral-ocr-4-1",
		Pages: []core.Page{{Index: 2, Markdown: "# Page three"}},
	}
}

func newExtractor(t *testing.T, store *fakeStorage, renderer *fakeRenderer) (*Extractor, *fakeClient) {
	t.Helper()
	client := &fakeClient{doc: testDocument()}
	return &Extractor{
		Client:      client,
		Credentials: fakeCredentials{key: "test-key"},
		Renderers: map[core.Format]core.Renderer{
			core.FormatInlineMarkdown:     renderer,
			core.FormatStandaloneMarkdown: renderer,
			core.FormatStandaloneHTML:     renderer,
		},
		Storage: store,
	}, client
}

func writeInput(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("%PDF-1.4 test"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractDerivesOutputInWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	store := newFakeStorage()
	renderer := &fakeRenderer{rendered: core.Rendered{Body: []byte("# hi\n")}}
	extractor, client := newExtractor(t, store, renderer)

	result, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath: writeInput(t, "document-1.pdf"),
		Format:    core.FormatInlineMarkdown,
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result.OutputPath != "document-1.md" {
		t.Fatalf("output = %q, want document-1.md", result.OutputPath)
	}
	if got := string(store.files["document-1.md"]); got != "# hi\n" {
		t.Fatalf("written body = %q", got)
	}
	if client.req.Model != config.DefaultModel {
		t.Fatalf("model = %q, want %q", client.req.Model, config.DefaultModel)
	}
	if client.req.Input.Kind != core.InputDocument || !strings.HasPrefix(client.req.Input.DataURL, "data:application/pdf;base64,") {
		t.Fatalf("unexpected input: %+v", client.req.Input)
	}
}

func TestExtractDerivedCollisionGetsSuffix(t *testing.T) {
	t.Chdir(t.TempDir())
	store := newFakeStorage()
	store.files["document-1.md"] = []byte("old")
	renderer := &fakeRenderer{rendered: core.Rendered{Body: []byte("new")}}
	extractor, _ := newExtractor(t, store, renderer)

	result, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath: writeInput(t, "document-1.pdf"),
		Format:    core.FormatInlineMarkdown,
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result.OutputPath != "document-1 (1).md" {
		t.Fatalf("output = %q, want document-1 (1).md", result.OutputPath)
	}
	if string(store.files["document-1.md"]) != "old" {
		t.Fatal("existing file was overwritten")
	}
}

func TestExtractExplicitExistingOutputFailsBeforeRequest(t *testing.T) {
	store := newFakeStorage()
	store.files["out.md"] = []byte("old")
	renderer := &fakeRenderer{}
	extractor, client := newExtractor(t, store, renderer)

	_, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath:  writeInput(t, "document.pdf"),
		OutputPath: "out.md",
		Format:     core.FormatInlineMarkdown,
	})
	if !errors.Is(err, core.ErrOutputExists) {
		t.Fatalf("err = %v, want ErrOutputExists", err)
	}
	if client.calls != 0 {
		t.Fatalf("client called %d times, want 0", client.calls)
	}
}

func TestExtractWritesImagesAndRewritesDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	store := newFakeStorage()
	renderer := &fakeRenderer{rendered: core.Rendered{
		Body:   []byte("![x](document-1_images/img-0.jpeg)\n"),
		Assets: []core.Asset{{Name: "img-0.jpeg", Data: []byte("jpeg")}},
	}}
	extractor, _ := newExtractor(t, store, renderer)

	result, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath:  writeInput(t, "document-1.pdf"),
		Format:     core.FormatInlineMarkdown,
		Extraction: core.ExtractImages,
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result.AssetDir != "document-1_images" {
		t.Fatalf("asset dir = %q", result.AssetDir)
	}
	if renderer.opts.ImageDir != "document-1_images" {
		t.Fatalf("ImageDir = %q", renderer.opts.ImageDir)
	}
	if got := string(store.files[filepath.Join("document-1_images", "img-0.jpeg")]); got != "jpeg" {
		t.Fatalf("asset body = %q", got)
	}
}

func TestExtractHTMLDoesNotWriteAssets(t *testing.T) {
	t.Chdir(t.TempDir())
	store := newFakeStorage()
	renderer := &fakeRenderer{rendered: core.Rendered{Body: []byte("<html></html>")}}
	extractor, _ := newExtractor(t, store, renderer)

	result, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath:  writeInput(t, "document.pdf"),
		Format:     core.FormatStandaloneHTML,
		Extraction: core.ExtractImages,
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result.AssetDir != "" {
		t.Fatalf("asset dir = %q, want empty for HTML", result.AssetDir)
	}
	if renderer.opts.ImageDir != "" {
		t.Fatalf("ImageDir = %q, want empty for HTML", renderer.opts.ImageDir)
	}
	if result.OutputPath != "document.html" {
		t.Fatalf("output = %q", result.OutputPath)
	}
}

func TestExtractWritesConfidenceSidecar(t *testing.T) {
	t.Chdir(t.TempDir())
	store := newFakeStorage()
	renderer := &fakeRenderer{rendered: core.Rendered{
		Body:       []byte("# doc\n"),
		Confidence: []byte("{\"granularity\":\"page\"}"),
	}}
	extractor, _ := newExtractor(t, store, renderer)

	result, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath:  writeInput(t, "document.pdf"),
		Format:     core.FormatInlineMarkdown,
		Confidence: core.ConfidencePage,
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result.ConfidencePath != "document.confidence.json" {
		t.Fatalf("confidence path = %q", result.ConfidencePath)
	}
	if string(store.files["document.confidence.json"]) != "{\"granularity\":\"page\"}" {
		t.Fatal("confidence sidecar not written")
	}
}

func TestExtractCleansAssetsWhenBodyWriteFails(t *testing.T) {
	t.Chdir(t.TempDir())
	store := newFakeStorage()
	store.failWrite = func(path string) error {
		if path == "document.md" {
			return errors.New("disk on fire")
		}
		return nil
	}
	renderer := &fakeRenderer{rendered: core.Rendered{
		Body:   []byte("# doc\n"),
		Assets: []core.Asset{{Name: "img-0.jpeg", Data: []byte("jpeg")}},
	}}
	extractor, _ := newExtractor(t, store, renderer)

	_, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath:  writeInput(t, "document.pdf"),
		Format:     core.FormatInlineMarkdown,
		Extraction: core.ExtractImages,
	})
	if err == nil || !strings.Contains(err.Error(), "disk on fire") {
		t.Fatalf("err = %v, want write failure", err)
	}
	if len(store.removed) == 0 || store.removed[0] != "document_images" {
		t.Fatalf("removed = %v, want image dir cleanup", store.removed)
	}
}

func TestExtractMapsOptions(t *testing.T) {
	store := newFakeStorage()
	renderer := &fakeRenderer{rendered: core.Rendered{Body: []byte("x")}}
	extractor, client := newExtractor(t, store, renderer)
	pages := []int{0, 3, 5}
	inputPath := writeInput(t, "doc.pdf")

	_, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath:     inputPath,
		Format:        core.FormatStandaloneMarkdown,
		Extraction:    core.ExtractHeaders | core.ExtractFooters,
		Confidence:    core.ConfidenceWord,
		Pages:         pages,
		IncludeBlocks: true,
		Model:         "mistral-ocr-2512",
	})
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if client.req.Model != "mistral-ocr-2512" || client.req.Confidence != core.ConfidenceWord {
		t.Fatalf("request = %+v", client.req)
	}
	if len(client.req.Pages) != 3 || client.req.Pages[2] != 5 {
		t.Fatalf("pages = %v", client.req.Pages)
	}
	if !client.req.IncludeBlocks || !client.req.Extraction.Has(core.ExtractHeaders) {
		t.Fatalf("request = %+v", client.req)
	}
	if renderer.opts.Title != "doc" || renderer.opts.Source != inputPath || renderer.opts.Model != "mistral-ocr-4-1" {
		t.Fatalf("render opts = %+v", renderer.opts)
	}
}

func TestExtractRejectsUnsupportedAndOversizedInput(t *testing.T) {
	store := newFakeStorage()
	renderer := &fakeRenderer{}
	extractor, client := newExtractor(t, store, renderer)

	for _, tc := range []struct {
		name string
		path string
		want error
	}{
		{"unsupported", writeInput(t, "document.zip"), core.ErrUnsupportedFile},
		{"oversized", sparseFile(t, "big.pdf", core.MaxDocumentBytes+1), core.ErrFileTooLarge},
		{"empty", emptyFile(t, "empty.pdf"), core.ErrEmptyFile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := extractor.Extract(context.Background(), ExtractRequest{
				InputPath: tc.path,
				Format:    core.FormatInlineMarkdown,
			})
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
	if client.calls != 0 {
		t.Fatalf("client called %d times", client.calls)
	}
}

func emptyFile(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func sparseFile(t *testing.T, name string, size int64) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := f.Close(); err != nil {
			t.Errorf("close %s: %v", name, err)
		}
	})
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestExtractMissingCredentialsDoesNotCallAPI(t *testing.T) {
	store := newFakeStorage()
	renderer := &fakeRenderer{}
	extractor, client := newExtractor(t, store, renderer)
	extractor.Credentials = fakeCredentials{err: core.ErrNotLoggedIn}

	_, err := extractor.Extract(context.Background(), ExtractRequest{
		InputPath: writeInput(t, "doc.pdf"),
		Format:    core.FormatInlineMarkdown,
	})
	if !errors.Is(err, core.ErrNotLoggedIn) {
		t.Fatalf("err = %v, want ErrNotLoggedIn", err)
	}
	if client.calls != 0 {
		t.Fatalf("client called %d times", client.calls)
	}
}
