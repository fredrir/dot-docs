package render

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"path"
	"regexp"
	"strings"
	"unicode"

	"github.com/fredrir/dot-docs/internal/core"
)

// imageRefPattern matches the inline image references the OCR API emits:
// ![alt text](image-id).
var imageRefPattern = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)

// dataURLPrefix starts a base64 image data URL such as
// "data:image/jpeg;base64,/9j/4AAQ...". The OCR API uses this form for
// image_base64, but plain base64 payloads are accepted as well.
const dataURLPrefix = "data:"

// decodedImage is an image payload plus the MIME type inferred for it.
type decodedImage struct {
	mime string
	data []byte
}

// imagePayload is a base64 payload plus the MIME type a data URL declared for
// it. Plain base64 payloads leave declared empty.
type imagePayload struct {
	data     string
	declared string
}

// imageHasData reports whether the API returned a payload for the image. A
// data URL with an empty payload counts as no data.
func imageHasData(img core.Image) bool {
	value := strings.TrimSpace(img.ImageBase64)
	if len(value) < len(dataURLPrefix) || !strings.EqualFold(value[:len(dataURLPrefix)], dataURLPrefix) {
		return value != ""
	}
	_, data, ok := strings.Cut(value[len(dataURLPrefix):], ",")
	if !ok {
		// Malformed data URL: report it as data so decoding fails loudly
		// instead of silently dropping the image.
		return true
	}
	return strings.TrimSpace(data) != ""
}

// parseImagePayload splits a base64 data URL into its payload and declared
// media type. Values without the data URL prefix are treated as plain base64.
func parseImagePayload(value string) (imagePayload, error) {
	if len(value) < len(dataURLPrefix) || !strings.EqualFold(value[:len(dataURLPrefix)], dataURLPrefix) {
		return imagePayload{data: value}, nil
	}
	header, data, ok := strings.Cut(value[len(dataURLPrefix):], ",")
	if !ok {
		return imagePayload{}, fmt.Errorf("malformed data URL: missing comma")
	}
	header, ok = strings.CutSuffix(strings.ToLower(strings.TrimSpace(header)), ";base64")
	if !ok {
		return imagePayload{}, fmt.Errorf("unsupported data URL encoding: only base64 is supported")
	}
	mediaType, _, _ := strings.Cut(header, ";")
	return imagePayload{data: strings.TrimSpace(data), declared: mediaType}, nil
}

// decodeImage decodes the base64 payload and infers its MIME type. Both plain
// base64 and base64 data URLs are accepted.
func decodeImage(img core.Image) (decodedImage, error) {
	payload, err := parseImagePayload(strings.TrimSpace(img.ImageBase64))
	if err != nil {
		return decodedImage{}, fmt.Errorf("decode image %q: %w", img.ID, err)
	}
	data, err := decodeImageBase64(payload.data)
	if err != nil {
		return decodedImage{}, fmt.Errorf("decode image %q: %w", img.ID, err)
	}
	return decodedImage{mime: imageMIME(img.ID, payload.declared, data), data: data}, nil
}

// decodeImageBase64 decodes standard base64 and tolerates data URLs that omit
// the trailing padding.
func decodeImageBase64(payload string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(payload)
	if err == nil {
		return data, nil
	}
	if unpadded, rawErr := base64.RawStdEncoding.DecodeString(payload); rawErr == nil {
		return unpadded, nil
	}
	return nil, err
}

// imageMIME prefers the extension of the API image id, then the media type
// declared by a data URL, then content sniffing, and finally falls back to JPEG
// for unidentifiable payloads.
func imageMIME(id, declared string, data []byte) string {
	if mime := mimeForExtension(path.Ext(id)); mime != "" {
		return mime
	}
	declared = strings.ToLower(strings.TrimSpace(declared))
	if strings.HasPrefix(declared, "image/") {
		return declared
	}
	detected := http.DetectContentType(data)
	if i := strings.IndexByte(detected, ';'); i >= 0 {
		detected = detected[:i]
	}
	if strings.HasPrefix(detected, "image/") {
		return detected
	}
	return "image/jpeg"
}

// mimeForExtension maps the image extensions the API uses to MIME types.
func mimeForExtension(ext string) string {
	switch strings.ToLower(ext) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	default:
		return ""
	}
}

// extensionForMIME returns the file extension used for generated asset names.
func extensionForMIME(mime string) string {
	switch mime {
	case "image/png":
		return "png"
	case "image/webp":
		return "webp"
	case "image/gif":
		return "gif"
	default:
		return "jpeg"
	}
}

// safeAssetName reports whether id can be used verbatim as a file name.
func safeAssetName(id string) bool {
	if id == "" || id == "." || id == ".." {
		return false
	}
	if strings.ContainsAny(id, `/\`) || strings.Contains(id, "..") {
		return false
	}
	for _, r := range id {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

// assetPlanner allocates document-wide unique, path safe image names and keeps
// the decoded payloads in document order.
type assetPlanner struct {
	used map[string]bool
	list []core.Asset
}

func newAssetPlanner() *assetPlanner {
	return &assetPlanner{used: make(map[string]bool)}
}

// addPage plans every image of a page and returns the id to file name mapping
// used to rewrite that page's markdown.
func (p *assetPlanner) addPage(page int, images []core.Image) (map[string]string, error) {
	names := make(map[string]string, len(images))
	for i, img := range images {
		if !imageHasData(img) {
			continue
		}
		decoded, err := decodeImage(img)
		if err != nil {
			return nil, err
		}
		names[img.ID] = p.add(page, i, img.ID, decoded)
	}
	return names, nil
}

// add reserves one asset name. The API image id is used while it is safe and
// unused; collisions get a page prefix and, as a last resort, a numeric suffix.
func (p *assetPlanner) add(page, index int, id string, img decodedImage) string {
	candidate := ""
	if safeAssetName(id) {
		candidate = id
		if p.used[strings.ToLower(candidate)] {
			candidate = fmt.Sprintf("p%d-%s", page+1, id)
		}
	} else {
		candidate = fmt.Sprintf("p%d-img-%d.%s", page+1, index+1, extensionForMIME(img.mime))
	}
	name := p.unique(candidate)
	p.used[strings.ToLower(name)] = true
	p.list = append(p.list, core.Asset{Name: name, Data: img.data})
	return name
}

// unique appends a numeric suffix until candidate is unused.
func (p *assetPlanner) unique(candidate string) string {
	if !p.used[strings.ToLower(candidate)] {
		return candidate
	}
	ext := path.Ext(candidate)
	stem := strings.TrimSuffix(candidate, ext)
	for n := 2; ; n++ {
		attempt := fmt.Sprintf("%s-%d%s", stem, n, ext)
		if !p.used[strings.ToLower(attempt)] {
			return attempt
		}
	}
}

// markdownImages plans image assets for markdown output and builds one
// id -> link replacement map per page. Assets are only produced when image
// extraction is enabled; links are only rewritten when an image directory is set.
func markdownImages(doc *core.Document, opts core.RenderOptions) ([]map[string]string, []core.Asset, error) {
	replacements := make([]map[string]string, len(doc.Pages))
	if !opts.Extraction.Has(core.ExtractImages) {
		return replacements, nil, nil
	}
	planner := newAssetPlanner()
	for i := range doc.Pages {
		names, err := planner.addPage(i, doc.Pages[i].Images)
		if err != nil {
			return nil, nil, err
		}
		if opts.ImageDir == "" {
			continue
		}
		links := make(map[string]string, len(names))
		for id, name := range names {
			links[id] = path.Join(opts.ImageDir, name)
		}
		replacements[i] = links
	}
	return replacements, planner.list, nil
}

// rewriteImageRefs replaces the destination of inline image references found in
// replacements. Unknown references and references without a replacement map are
// left byte for byte intact.
func rewriteImageRefs(markdown string, replacements map[string]string) string {
	if len(replacements) == 0 || !strings.Contains(markdown, "![") {
		return markdown
	}
	return imageRefPattern.ReplaceAllStringFunc(markdown, func(ref string) string {
		match := imageRefPattern.FindStringSubmatch(ref)
		target, ok := replacements[match[2]]
		if !ok {
			return ref
		}
		return "![" + match[1] + "](" + markdownDestination(target) + ")"
	})
}

// markdownDestination renders a link target as a CommonMark angle-bracket
// destination. Relative paths derived from file names may contain spaces,
// parentheses or control characters, which would otherwise end the
// destination early and turn the image into literal text. Characters that
// cannot appear inside <...> are percent-encoded.
func markdownDestination(target string) string {
	escaper := strings.NewReplacer(
		`\`, `%5C`,
		`<`, `%3C`,
		`>`, `%3E`,
		"\n", `%0A`,
		"\r", `%0D`,
		"\t", `%09`,
	)
	return "<" + escaper.Replace(target) + ">"
}
