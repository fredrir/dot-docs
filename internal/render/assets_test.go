package render

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
	"unicode"

	"github.com/fredrir/mistral-cli/internal/core"
)

func base64String(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

func assertSafeName(t *testing.T, name string) {
	t.Helper()
	if name == "" || name == "." || name == ".." {
		t.Fatalf("asset name %q is empty or relative", name)
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		t.Fatalf("asset name %q contains a path separator or dot dot", name)
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			t.Fatalf("asset name %q contains a control character", name)
		}
	}
}

func TestMarkdownImageAssets(t *testing.T) {
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	tests := []struct {
		name       string
		pages      []core.Page
		opts       core.RenderOptions
		wantNames  []string
		wantBodies []string
		assetData  map[string]string
	}{
		{
			name: "unique ids become file names and links are rewritten",
			pages: []core.Page{
				{
					Markdown: "![figure](img-0.png)\n",
					Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("first")}},
				},
				{
					Markdown: "![chart](img-1.jpeg)\n",
					Images:   []core.Image{{ID: "img-1.jpeg", ImageBase64: base64String("second")}},
				},
			},
			opts:      core.RenderOptions{Extraction: core.ExtractImages, ImageDir: "doc_images"},
			wantNames: []string{"img-0.png", "img-1.jpeg"},
			wantBodies: []string{
				"![figure](<doc_images/img-0.png>)",
				"![chart](<doc_images/img-1.jpeg>)",
			},
			assetData: map[string]string{"img-0.png": "first", "img-1.jpeg": "second"},
		},
		{
			name: "duplicate ids are prefixed per page",
			pages: []core.Page{
				{
					Markdown: "![first](img-0.png)\n",
					Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("first")}},
				},
				{
					Markdown: "![second](img-0.png)\n",
					Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("second")}},
				},
			},
			opts:      core.RenderOptions{Extraction: core.ExtractImages, ImageDir: "pics"},
			wantNames: []string{"img-0.png", "p2-img-0.png"},
			wantBodies: []string{
				"![first](<pics/img-0.png>)",
				"![second](<pics/p2-img-0.png>)",
			},
			assetData: map[string]string{"img-0.png": "first", "p2-img-0.png": "second"},
		},
		{
			name: "unsafe ids get generated names",
			pages: []core.Page{{
				Markdown: "![evil](../evil.png)\n",
				Images: []core.Image{
					{ID: "../evil.png", ImageBase64: base64String("one")},
					{ID: "a/b.png", ImageBase64: base64String("two")},
					{ID: `a\b.png`, ImageBase64: base64String("three")},
					{ID: "bad\nname.png", ImageBase64: base64String("four")},
					{ID: "", ImageBase64: base64.StdEncoding.EncodeToString(gif)},
				},
			}},
			opts:      core.RenderOptions{Extraction: core.ExtractImages, ImageDir: "assets"},
			wantNames: []string{"p1-img-1.png", "p1-img-2.png", "p1-img-3.png", "p1-img-4.png", "p1-img-5.gif"},
			wantBodies: []string{
				"![evil](<assets/p1-img-1.png>)",
			},
			assetData: map[string]string{"p1-img-5.gif": string(gif)},
		},
		{
			name: "spaces and parentheses in the image directory stay one link",
			pages: []core.Page{{
				Markdown: "![figure](img-0.png)\n",
				Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("data")}},
			}},
			opts:       core.RenderOptions{Extraction: core.ExtractImages, ImageDir: "my report (1)_images"},
			wantNames:  []string{"img-0.png"},
			wantBodies: []string{"![figure](<my report (1)_images/img-0.png>)"},
		},
		{
			name: "empty image directory keeps links but still writes assets",
			pages: []core.Page{{
				Markdown: "![figure](img-0.png)\n",
				Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("data")}},
			}},
			opts:       core.RenderOptions{Extraction: core.ExtractImages},
			wantNames:  []string{"img-0.png"},
			wantBodies: []string{"![figure](img-0.png)"},
		},
		{
			name: "links only to unknown ids are untouched",
			pages: []core.Page{{
				Markdown: "![figure](missing.png)\n",
				Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("data")}},
			}},
			opts:       core.RenderOptions{Extraction: core.ExtractImages, ImageDir: "images"},
			wantNames:  []string{"img-0.png"},
			wantBodies: []string{"![figure](missing.png)"},
		},
		{
			name: "image without payload emits no asset",
			pages: []core.Page{{
				Markdown: "![figure](empty.png)\n",
				Images:   []core.Image{{ID: "empty.png"}},
			}},
			opts:       core.RenderOptions{Extraction: core.ExtractImages, ImageDir: "images"},
			wantBodies: []string{"![figure](empty.png)"},
		},
		{
			name: "no image extraction leaves links and assets alone",
			pages: []core.Page{{
				Markdown: "![figure](img-0.png)\n",
				Images:   []core.Image{{ID: "img-0.png", ImageBase64: base64String("data")}},
			}},
			opts:       core.RenderOptions{},
			wantBodies: []string{"![figure](img-0.png)"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.opts.Format = core.FormatInlineMarkdown
			rendered, err := Renderers()[core.FormatInlineMarkdown].Render(&core.Document{Pages: tt.pages}, tt.opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			body := string(rendered.Body)
			for _, want := range tt.wantBodies {
				if !strings.Contains(body, want) {
					t.Errorf("body does not contain %q:\n%s", want, body)
				}
			}
			if len(rendered.Assets) != len(tt.wantNames) {
				t.Fatalf("assets = %d, want %d", len(rendered.Assets), len(tt.wantNames))
			}
			seen := make(map[string]bool, len(rendered.Assets))
			for i, asset := range rendered.Assets {
				assertSafeName(t, asset.Name)
				if asset.Name != tt.wantNames[i] {
					t.Errorf("asset %d name = %q, want %q", i, asset.Name, tt.wantNames[i])
				}
				if seen[asset.Name] {
					t.Errorf("duplicate asset name %q", asset.Name)
				}
				seen[asset.Name] = true
				if want, ok := tt.assetData[asset.Name]; ok && !bytes.Equal(asset.Data, []byte(want)) {
					t.Errorf("asset %q data = %q, want %q", asset.Name, asset.Data, want)
				}
			}
		})
	}
}

func TestImageDecodeErrors(t *testing.T) {
	doc := &core.Document{Pages: []core.Page{{
		Markdown: "![figure](broken.png)",
		Images:   []core.Image{{ID: "broken.png", ImageBase64: "not base64!"}},
	}}}
	for _, format := range []core.Format{
		core.FormatInlineMarkdown,
		core.FormatStandaloneMarkdown,
		core.FormatStandaloneHTML,
	} {
		t.Run(format.String(), func(t *testing.T) {
			_, err := Renderers()[format].Render(doc, core.RenderOptions{
				Format:     format,
				Extraction: core.ExtractImages,
				ImageDir:   "images",
			})
			if err == nil {
				t.Fatal("Render() error = nil, want a base64 decode error")
			}
		})
	}
}

func TestSafeAssetName(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{"img-0.png", true},
		{"rId-1234.jpeg", true},
		{"image", true},
		{"", false},
		{".", false},
		{"..", false},
		{"a/b.png", false},
		{`a\b.png`, false},
		{"a..b.png", false},
		{"bad\nname.png", false},
		{"bad\x7fname.png", false},
	}
	for _, tt := range tests {
		if got := safeAssetName(tt.id); got != tt.want {
			t.Errorf("safeAssetName(%q) = %v, want %v", tt.id, got, tt.want)
		}
	}
}

func TestImageMIME(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n0000")
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	tests := []struct {
		name string
		id   string
		data []byte
		want string
	}{
		{"extension wins over content", "img-0.PNG", []byte("not an image"), "image/png"},
		{"jpeg extension", "img-0.jpeg", nil, "image/jpeg"},
		{"content sniffing", "", png, "image/png"},
		{"content sniffing gif", "", gif, "image/gif"},
		{"fallback", "", []byte("plain text"), "image/jpeg"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := imageMIME(tt.id, tt.data); got != tt.want {
				t.Fatalf("imageMIME(%q, ...) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}

func TestMarkdownDestination(t *testing.T) {
	tests := []struct {
		target string
		want   string
	}{
		{"images/img-0.png", "<images/img-0.png>"},
		{"my report (1)_images/img-0.png", "<my report (1)_images/img-0.png>"},
		{"weird<name>.png", "<weird%3Cname%3E.png>"},
		{"line\nbreak.png", "<line%0Abreak.png>"},
		{`back\slash.png`, `<back%5Cslash.png>`},
	}
	for _, tt := range tests {
		if got := markdownDestination(tt.target); got != tt.want {
			t.Errorf("markdownDestination(%q) = %q, want %q", tt.target, got, tt.want)
		}
	}
}
