package core

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParsePages(t *testing.T) {
	tests := []struct {
		name string
		spec string
		want []int
	}{
		{"empty means all", "", nil},
		{"single page", "1", []int{0}},
		{"range", "2-4", []int{1, 2, 3}},
		{"mixed", "1-4,6-7", []int{0, 1, 2, 3, 5, 6}},
		{"spaces", " 3 , 1-2 ", []int{0, 1, 2}},
		{"deduplicated and sorted", "3,1,3,2", []int{0, 1, 2}},
		{"adjacent ranges", "1-2,2-3", []int{0, 1, 2}},
		{"last page of a document", "1000", []int{999}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := ParsePages(test.spec)
			if err != nil {
				t.Fatalf("ParsePages(%q): %v", test.spec, err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("ParsePages(%q) = %v, want %v", test.spec, got, test.want)
			}
		})
	}
}

func TestParsePagesRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		spec string
		want string
	}{
		{"0", "start at 1"},
		{"0-3", "start at 1"},
		{"-1", "page numbers like"},
		{"2-1", "range end is before its start"},
		{"1,,2", "empty range"},
		{"1-", "page numbers like"},
		{"a", "page numbers like"},
		{"1-b", "page numbers like"},
		{"1-1001", "more than 1000 pages"},
		{"  ", ""},
	}
	for _, test := range tests {
		t.Run(test.spec, func(t *testing.T) {
			got, err := ParsePages(test.spec)
			if test.want == "" {
				if err != nil {
					t.Fatalf("ParsePages(%q): %v", test.spec, err)
				}
				if got != nil {
					t.Fatalf("ParsePages(%q) = %v, want nil", test.spec, got)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("ParsePages(%q) error = %v, want it to mention %q", test.spec, err, test.want)
			}
		})
	}
}

func TestParseExtraction(t *testing.T) {
	tests := []struct {
		spec string
		want Extraction
	}{
		{"", 0},
		{"none", 0},
		{"images", ExtractImages},
		{" IMAGES ", ExtractImages},
		{"image", ExtractImages},
		{"header", ExtractHeaders},
		{"headers", ExtractHeaders},
		{"footer", ExtractFooters},
		{"images,header,footer", ExtractImages | ExtractHeaders | ExtractFooters},
		{"header, footer", ExtractHeaders | ExtractFooters},
	}
	for _, test := range tests {
		t.Run(test.spec, func(t *testing.T) {
			got, err := ParseExtraction(test.spec)
			if err != nil {
				t.Fatalf("ParseExtraction(%q): %v", test.spec, err)
			}
			if got != test.want {
				t.Fatalf("ParseExtraction(%q) = %v, want %v", test.spec, got, test.want)
			}
		})
	}

	if _, err := ParseExtraction("images,attachments"); err == nil {
		t.Fatal("ParseExtraction accepted an unknown token")
	}
}

func TestExtractionStringAndHas(t *testing.T) {
	tests := []struct {
		extraction Extraction
		want       string
	}{
		{0, "none"},
		{ExtractImages, "images"},
		{ExtractHeaders, "header"},
		{ExtractFooters, "footer"},
		{ExtractImages | ExtractFooters, "images,footer"},
		{ExtractImages | ExtractHeaders | ExtractFooters, "images,header,footer"},
	}
	for _, test := range tests {
		if got := test.extraction.String(); got != test.want {
			t.Errorf("%v.String() = %q, want %q", test.extraction, got, test.want)
		}
	}

	all := ExtractImages | ExtractHeaders | ExtractFooters
	if !all.Has(ExtractImages | ExtractHeaders) {
		t.Error("Has() rejected a subset")
	}
	if !all.Has(ExtractImages | ExtractFooters) {
		t.Error("Has() rejected a subset with two bits")
	}
	if ExtractImages.Has(ExtractHeaders) {
		t.Error("Has() accepted a bit that is not set")
	}
}

func TestParseConfidence(t *testing.T) {
	tests := []struct {
		spec string
		want ConfidenceLevel
	}{
		{"", ConfidenceNone},
		{"none", ConfidenceNone},
		{"NONE", ConfidenceNone},
		{"page", ConfidencePage},
		{" block ", ConfidenceBlock},
		{"word", ConfidenceWord},
	}
	for _, test := range tests {
		t.Run(test.spec, func(t *testing.T) {
			got, err := ParseConfidence(test.spec)
			if err != nil {
				t.Fatalf("ParseConfidence(%q): %v", test.spec, err)
			}
			if got != test.want {
				t.Fatalf("ParseConfidence(%q) = %v, want %v", test.spec, got, test.want)
			}
		})
	}

	if _, err := ParseConfidence("blocky"); err == nil {
		t.Fatal("ParseConfidence accepted an unknown value")
	}
}

func TestConfidenceString(t *testing.T) {
	tests := []struct {
		level ConfidenceLevel
		want  string
	}{
		{ConfidenceNone, "none"},
		{ConfidencePage, "page"},
		{ConfidenceBlock, "block"},
		{ConfidenceWord, "word"},
		{ConfidenceLevel(99), "unknown"},
	}
	for _, test := range tests {
		if got := test.level.String(); got != test.want {
			t.Errorf("ConfidenceLevel(%d).String() = %q, want %q", test.level, got, test.want)
		}
	}
}

func TestFormatStringAndExtension(t *testing.T) {
	tests := []struct {
		format   Format
		wantName string
		wantExt  string
	}{
		{FormatInlineMarkdown, "inline-markdown", ".md"},
		{FormatStandaloneMarkdown, "standalone-markdown", ".md"},
		{FormatStandaloneHTML, "standalone-html", ".html"},
		{Format(99), "unknown", ".md"},
	}
	for _, test := range tests {
		if got := test.format.String(); got != test.wantName {
			t.Errorf("Format(%d).String() = %q, want %q", test.format, got, test.wantName)
		}
		if got := test.format.Extension(); got != test.wantExt {
			t.Errorf("Format(%d).Extension() = %q, want %q", test.format, got, test.wantExt)
		}
	}
}

func TestSupportedExtensionsSortedAndDotted(t *testing.T) {
	got := SupportedExtensions()
	if len(got) == 0 {
		t.Fatal("SupportedExtensions returned nothing")
	}
	for i, ext := range got {
		if !strings.HasPrefix(ext, ".") {
			t.Errorf("extension %q is missing its leading dot", ext)
		}
		if i > 0 && got[i-1] >= ext {
			t.Fatalf("extensions are not sorted: %q before %q", got[i-1], ext)
		}
	}
}

func TestBuildInput(t *testing.T) {
	tests := []struct {
		name string
		path string
		want FileType
		kind InputKind
	}{
		{"pdf", "/tmp/docs/report.pdf", FileType{"application/pdf", InputDocument}, InputDocument},
		{"docx", "letter.docx", FileType{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", InputDocument}, InputDocument},
		{"epub", "book.epub", FileType{"application/epub+zip", InputDocument}, InputDocument},
		{"csv", "sheet.csv", FileType{"text/csv", InputDocument}, InputDocument},
		{"png", "scan.png", FileType{"image/png", InputImage}, InputImage},
		{"jpeg", "photo.jpeg", FileType{"image/jpeg", InputImage}, InputImage},
		{"jpg", "photo.JPG", FileType{"image/jpeg", InputImage}, InputImage},
		{"webp", "image.webp", FileType{"image/webp", InputImage}, InputImage},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := []byte("payload")
			input, err := BuildInput(test.path, data)
			if err != nil {
				t.Fatalf("BuildInput: %v", err)
			}
			if input.MIME != test.want.MIME || input.Kind != test.kind {
				t.Fatalf("input = %+v, want MIME %q kind %v", input, test.want.MIME, test.kind)
			}
			if input.Bytes != int64(len(data)) {
				t.Fatalf("Bytes = %d, want %d", input.Bytes, len(data))
			}
			if want := "data:" + test.want.MIME + ";base64,"; !strings.HasPrefix(input.DataURL, want) {
				t.Fatalf("DataURL = %q, want prefix %q", input.DataURL, want)
			}
			if got := input.DataURL[strings.Index(input.DataURL, ";base64,")+len(";base64,"):]; got != "cGF5bG9hZA==" {
				t.Fatalf("DataURL payload = %q", got)
			}
			if input.Filename != strings.TrimPrefix(test.path, "/tmp/docs/") {
				t.Fatalf("Filename = %q", input.Filename)
			}
		})
	}
}

func TestBuildInputRejects(t *testing.T) {
	if _, err := BuildInput("archive.zip", []byte("x")); !errors.Is(err, ErrUnsupportedFile) {
		t.Fatalf("unsupported: err = %v, want ErrUnsupportedFile", err)
	} else if !strings.Contains(err.Error(), ".pdf") || !strings.Contains(err.Error(), ".png") {
		t.Fatalf("unsupported error does not list supported extensions: %v", err)
	}

	if _, err := BuildInput("empty.pdf", nil); !errors.Is(err, ErrEmptyFile) {
		t.Fatalf("empty: err = %v, want ErrEmptyFile", err)
	}
}

func TestBuildInputSizeLimit(t *testing.T) {
	data := make([]byte, MaxDocumentBytes+1)
	if _, err := BuildInput("limit.pdf", data[:MaxDocumentBytes]); err != nil {
		t.Fatalf("payload at the limit was rejected: %v", err)
	}
	_, err := BuildInput("limit.pdf", data)
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("oversized: err = %v, want ErrFileTooLarge", err)
	}
	if !strings.Contains(err.Error(), "50 MB") {
		t.Fatalf("oversized error does not state the 50 MB limit: %v", err)
	}
}
