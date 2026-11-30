// Package app contains the application services. They orchestrate the core
// ports and contain no presentation or transport code.
package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// ExtractRequest is one document to OCR.
type ExtractRequest struct {
	InputPath  string
	OutputPath string // optional; derived from InputPath when empty
	Model      string
	Format     core.Format
	Extraction core.Extraction
	Confidence core.ConfidenceLevel
	Pages      []int // zero-based
	// IncludeBlocks requests paragraph-level bounding boxes (API include_blocks).
	IncludeBlocks bool
}

// ExtractResult reports what was written.
type ExtractResult struct {
	OutputPath     string
	AssetDir       string
	ConfidencePath string
	Pages          int
}

// Extractor is the central application service: validate, resolve credentials,
// call OCR, render, persist.
type Extractor struct {
	Client      core.OCRClient
	Credentials core.CredentialProvider
	Renderers   map[core.Format]core.Renderer
	Storage     core.Storage
}

// Extract runs the full lifecycle for one document.
func (e *Extractor) Extract(ctx context.Context, req ExtractRequest) (ExtractResult, error) {
	var result ExtractResult

	input, err := readInput(req.InputPath)
	if err != nil {
		return result, err
	}
	if len(req.Pages) > core.MaxDocumentPages {
		return result, fmt.Errorf("too many pages requested: %d, the limit is %d", len(req.Pages), core.MaxDocumentPages)
	}
	renderer, ok := e.Renderers[req.Format]
	if !ok {
		return result, fmt.Errorf("%w %q", core.ErrNoRenderer, req.Format)
	}
	model := req.Model
	if model == "" {
		model = config.DefaultModel
	}

	// Resolve every destination before spending a request, so a name clash or
	// an unwritable location fails fast.
	outputPath, err := e.resolveOutput(req.InputPath, req.OutputPath, req.Format)
	if err != nil {
		return result, err
	}
	result.OutputPath = outputPath

	imageDir, assetDir := "", ""
	if req.Format != core.FormatStandaloneHTML && req.Extraction.Has(core.ExtractImages) {
		imageDir, assetDir, err = e.resolveAssetDir(outputPath)
		if err != nil {
			return result, err
		}
	}

	apiKey, err := e.Credentials.APIKey(ctx)
	if err != nil {
		return result, err
	}

	doc, err := e.Client.Process(ctx, apiKey, core.OCRRequest{
		Model:         model,
		Input:         input,
		Pages:         req.Pages,
		IncludeBlocks: req.IncludeBlocks,
		Confidence:    req.Confidence,
		Extraction:    req.Extraction,
	})
	if err != nil {
		return result, err
	}
	result.Pages = len(doc.Pages)

	renderedModel := doc.Model
	if renderedModel == "" {
		renderedModel = model
	}
	rendered, err := renderer.Render(doc, core.RenderOptions{
		Format:     req.Format,
		Extraction: req.Extraction,
		Confidence: req.Confidence,
		ImageDir:   imageDir,
		Title:      documentTitle(req.InputPath),
		Source:     req.InputPath,
		Model:      renderedModel,
		PageCount:  len(doc.Pages),
	})
	if err != nil {
		return result, fmt.Errorf("render %s: %w", req.Format, err)
	}

	confidencePath, err := e.persist(result.OutputPath, assetDir, rendered)
	if err != nil {
		return result, err
	}
	result.AssetDir = assetDir
	result.ConfidencePath = confidencePath
	return result, nil
}

// persist writes assets and the confidence sidecar first and the main artifact
// last, so a partially written document never looks like a successful
// conversion. It returns the path of the sidecar it wrote, if any.
func (e *Extractor) persist(outputPath, assetDir string, rendered core.Rendered) (string, error) {
	confidencePath := ""
	if rendered.Confidence != nil {
		var err error
		confidencePath, err = e.uniquePath(strings.TrimSuffix(outputPath, filepath.Ext(outputPath)) + ".confidence.json")
		if err != nil {
			return "", err
		}
	}

	if assetDir != "" && len(rendered.Assets) > 0 {
		if err := e.Storage.Mkdir(assetDir); err != nil {
			return "", fmt.Errorf("create image directory: %w", err)
		}
		for _, asset := range rendered.Assets {
			path := filepath.Join(assetDir, filepath.FromSlash(asset.Name))
			parent := filepath.Dir(path)
			if err := e.Storage.Mkdir(parent); err != nil {
				e.cleanup(assetDir, "")
				return "", fmt.Errorf("create image directory: %w", err)
			}
			if err := e.Storage.WriteAtomic(path, asset.Data, 0o644); err != nil {
				e.cleanup(assetDir, "")
				return "", fmt.Errorf("write image %s: %w", asset.Name, err)
			}
		}
	}
	if confidencePath != "" {
		if err := e.Storage.WriteAtomic(confidencePath, rendered.Confidence, 0o644); err != nil {
			e.cleanup(assetDir, "")
			return "", fmt.Errorf("write confidence scores: %w", err)
		}
	}
	if err := e.Storage.WriteAtomic(outputPath, rendered.Body, 0o644); err != nil {
		e.cleanup(assetDir, confidencePath)
		return "", fmt.Errorf("write %s: %w", outputPath, err)
	}
	return confidencePath, nil
}

func (e *Extractor) cleanup(assetDir, confidencePath string) {
	if assetDir != "" {
		_ = e.Storage.RemoveAll(assetDir)
	}
	if confidencePath != "" {
		_ = e.Storage.RemoveAll(confidencePath)
	}
}

// readInput stats the input before reading so oversized or non-regular files
// fail without loading them into memory.
func readInput(path string) (core.Input, error) {
	info, err := os.Stat(path)
	if err != nil {
		return core.Input{}, fmt.Errorf("read %s: %w", path, err)
	}
	if info.IsDir() {
		return core.Input{}, fmt.Errorf("read %s: is a directory", path)
	}
	if info.Size() > core.MaxDocumentBytes {
		return core.Input{}, fmt.Errorf("%w: %s is larger than the %d MB limit",
			core.ErrFileTooLarge, path, core.MaxDocumentBytes/1_000_000)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return core.Input{}, fmt.Errorf("read %s: %w", path, err)
	}
	return core.BuildInput(path, data)
}

// resolveOutput returns the path to write. An explicit destination must not
// exist; a derived destination gets a " (n)" suffix instead of overwriting.
func (e *Extractor) resolveOutput(inputPath, explicitPath string, format core.Format) (string, error) {
	if explicitPath != "" {
		exists, err := e.Storage.Exists(explicitPath)
		if err != nil {
			return "", fmt.Errorf("inspect %s: %w", explicitPath, err)
		}
		if exists {
			return "", fmt.Errorf("%w: %s", core.ErrOutputExists, explicitPath)
		}
		return explicitPath, nil
	}
	name := strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath)) + format.Extension()
	return e.uniquePath(name)
}

// resolveAssetDir picks an unused directory next to the output file and returns
// the relative image directory used in markdown plus its absolute path.
func (e *Extractor) resolveAssetDir(outputPath string) (imageDir, assetDir string, err error) {
	stem := strings.TrimSuffix(filepath.Base(outputPath), filepath.Ext(outputPath))
	dir := filepath.Dir(outputPath)
	base := stem + "_images"
	assetDir, err = e.uniqueDir(filepath.Join(dir, base))
	if err != nil {
		return "", "", err
	}
	return filepath.Base(assetDir), assetDir, nil
}

// uniqueDir appends " (n)" until dir does not exist. Unlike uniquePath it
// treats the whole name as a stem, so dots inside it are preserved.
func (e *Extractor) uniqueDir(dir string) (string, error) {
	candidate := dir
	for n := 1; n < 10000; n++ {
		exists, err := e.Storage.Exists(candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s (%d)", dir, n)
	}
	return "", fmt.Errorf("cannot find a free directory name for %s", dir)
}

// uniquePath appends " (n)" before the extension until path does not exist.
func (e *Extractor) uniquePath(path string) (string, error) {
	exists, err := e.Storage.Exists(path)
	if err != nil {
		return "", err
	}
	if !exists {
		return path, nil
	}
	ext := filepath.Ext(path)
	stem := strings.TrimSuffix(path, ext)
	for n := 1; n < 10000; n++ {
		candidate := fmt.Sprintf("%s (%d)%s", stem, n, ext)
		if exists, err = e.Storage.Exists(candidate); err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("cannot find a free file name for %s", path)
}

func documentTitle(inputPath string) string {
	base := filepath.Base(inputPath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
