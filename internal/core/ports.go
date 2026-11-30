package core

import (
	"context"
	"io/fs"
)

type OCRClient interface {
	Process(ctx context.Context, apiKey string, req OCRRequest) (*Document, error)
}

type KeyVerifier interface {
	VerifyKey(ctx context.Context, apiKey string) error
}

type CredentialStore interface {
	Set(apiKey string) error
	Get() (string, error)
	Delete() error
}

type CredentialProvider interface {
	APIKey(ctx context.Context) (string, error)
}

type Renderer interface {
	Render(doc *Document, opts RenderOptions) (Rendered, error)
}

type RenderOptions struct {
	Format     Format
	Extraction Extraction
	Confidence ConfidenceLevel
	ImageDir  string
	Title     string
	Source    string
	Model     string
	PageCount int
}

type Rendered struct {
	Body       []byte
	Assets     []Asset
	Confidence []byte
}

type Asset struct {
	Name string
	Data []byte
}

type Storage interface {
	Exists(path string) (bool, error)
	Mkdir(dir string) error
	WriteAtomic(path string, data []byte, perm fs.FileMode) error
	RemoveAll(path string) error
}
