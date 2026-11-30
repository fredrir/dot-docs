package core

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// MaxDocumentBytes is the documented Mistral OCR limit for a document
	// (50 MB, decimal).
	MaxDocumentBytes = 50_000_000
	// MaxDocumentPages is the documented Mistral OCR page limit.
	MaxDocumentPages = 1000
)

// FileType maps a supported extension to the MIME type sent to the API and the
// chunk kind used for it.
type FileType struct {
	MIME string
	Kind InputKind
}

var fileTypes = map[string]FileType{
	".pdf":  {"application/pdf", InputDocument},
	".docx": {"application/vnd.openxmlformats-officedocument.wordprocessingml.document", InputDocument},
	".doc":  {"application/msword", InputDocument},
	".pptx": {"application/vnd.openxmlformats-officedocument.presentationml.presentation", InputDocument},
	".ppt":  {"application/vnd.ms-powerpoint", InputDocument},
	".xlsx": {"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", InputDocument},
	".xls":  {"application/vnd.ms-excel", InputDocument},
	".csv":  {"text/csv", InputDocument},
	".txt":  {"text/plain", InputDocument},
	".rtf":  {"application/rtf", InputDocument},
	".epub": {"application/epub+zip", InputDocument},
	".png":  {"image/png", InputImage},
	".jpg":  {"image/jpeg", InputImage},
	".jpeg": {"image/jpeg", InputImage},
	".webp": {"image/webp", InputImage},
}

// LookupFileType reports the file type for path, based on its extension.
func LookupFileType(path string) (FileType, bool) {
	t, ok := fileTypes[strings.ToLower(filepath.Ext(path))]
	return t, ok
}

// SupportedExtensions returns every accepted extension, sorted, including the
// leading dot.
func SupportedExtensions() []string {
	exts := make([]string, 0, len(fileTypes))
	for ext := range fileTypes {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	return exts
}

// BuildInput validates data for filename and encodes it as a base64 data URL.
// The Mistral OCR API accepts documents inline; no upload round trip is needed.
func BuildInput(filename string, data []byte) (Input, error) {
	fileType, ok := LookupFileType(filename)
	if !ok {
		return Input{}, fmt.Errorf("%w %q: supported: %s",
			ErrUnsupportedFile, filepath.Ext(filename), strings.Join(SupportedExtensions(), ", "))
	}
	if len(data) == 0 {
		return Input{}, fmt.Errorf("%w: %s", ErrEmptyFile, filename)
	}
	if len(data) > MaxDocumentBytes {
		return Input{}, fmt.Errorf("%w: %s is %s, the limit is %s",
			ErrFileTooLarge, filepath.Base(filename), humanBytes(int64(len(data))), humanBytes(MaxDocumentBytes))
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	return Input{
		Filename: filepath.Base(filename),
		MIME:     fileType.MIME,
		Kind:     fileType.Kind,
		DataURL:  "data:" + fileType.MIME + ";base64," + encoded,
		Bytes:    int64(len(data)),
	}, nil
}

func humanBytes(n int64) string {
	const mb = 1_000_000
	if n < mb {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.0f MB", float64(n)/mb)
}
