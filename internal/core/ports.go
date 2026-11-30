package core

import (
	"context"
	"io/fs"
)

// OCRClient talks to the Mistral OCR API.
type OCRClient interface {
	// Process runs OCR on req using apiKey and returns the normalized document.
	Process(ctx context.Context, apiKey string, req OCRRequest) (*Document, error)
}

// KeyVerifier checks that an API key is accepted by the API without consuming
// OCR pages.
type KeyVerifier interface {
	VerifyKey(ctx context.Context, apiKey string) error
}

// CredentialStore persists the API key in a secure, OS native store.
type CredentialStore interface {
	// Set stores or replaces the key.
	Set(apiKey string) error
	// Get returns ErrNotLoggedIn when no key is stored.
	Get() (string, error)
	// Delete removes the stored key. It succeeds when nothing is stored.
	Delete() error
}

// CredentialProvider resolves the key used for a request. Implementations
// prefer a key supplied by the environment over the credential store.
type CredentialProvider interface {
	APIKey(ctx context.Context) (string, error)
}

// Renderer turns a normalized document into file content plus the assets that
// belong to it. Renderers never touch the filesystem.
type Renderer interface {
	Render(doc *Document, opts RenderOptions) (Rendered, error)
}

// RenderOptions carries everything a renderer needs beyond the document.
type RenderOptions struct {
	Format     Format
	Extraction Extraction
	Confidence ConfidenceLevel
	// ImageDir is the slash separated directory, relative to the output file,
	// where extracted images are written. Empty for self contained formats.
	ImageDir  string
	Title     string
	Source    string
	Model     string
	PageCount int
}

// Rendered is the result of rendering: the main file body, the assets that are
// referenced by name, and an optional confidence JSON sidecar.
type Rendered struct {
	Body       []byte
	Assets     []Asset
	Confidence []byte
}

// Asset is a binary file referenced by the rendered body.
type Asset struct {
	Name string
	Data []byte
}

// Storage is the filesystem port used by the extraction service. Every
// operation is non-destructive: writers refuse to overwrite existing files.
type Storage interface {
	// Exists reports whether path exists (file or directory).
	Exists(path string) (bool, error)
	// Mkdir creates dir and any missing parents.
	Mkdir(dir string) error
	// WriteAtomic writes data to path atomically and fails if path exists.
	WriteAtomic(path string, data []byte, perm fs.FileMode) error
	// RemoveAll removes path and everything below it.
	RemoveAll(path string) error
}
