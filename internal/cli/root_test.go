package cli

import (
	"errors"
	"strings"
	"testing"

	"github.com/fredrir/mistral-cli/internal/app"
	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

func TestExtractDefaults(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract", "document.pdf")
	requireSuccess(t, res)

	if len(fake.extractCalls) != 1 {
		t.Fatalf("extract calls = %d, want 1", len(fake.extractCalls))
	}
	req := fake.extractCalls[0]
	if req.InputPath != "document.pdf" {
		t.Errorf("InputPath = %q, want document.pdf", req.InputPath)
	}
	if req.OutputPath != "" {
		t.Errorf("OutputPath = %q, want empty", req.OutputPath)
	}
	if req.Model != config.DefaultModel {
		t.Errorf("Model = %q, want %q", req.Model, config.DefaultModel)
	}
	if req.Format != core.FormatInlineMarkdown {
		t.Errorf("Format = %v, want inline markdown", req.Format)
	}
	if req.Extraction != core.DefaultExtraction {
		t.Errorf("Extraction = %v, want images", req.Extraction)
	}
	if req.Confidence != core.ConfidenceNone {
		t.Errorf("Confidence = %v, want none", req.Confidence)
	}
	if !req.IncludeBlocks {
		t.Error("IncludeBlocks = false, want true")
	}
	if req.Pages != nil {
		t.Errorf("Pages = %v, want nil", req.Pages)
	}
	if res.stdout != "✓ /tmp/document.md\n" {
		t.Errorf("stdout = %q, want the artifact path line", res.stdout)
	}
	if strings.Contains(res.stdout, "\x1b[") {
		t.Errorf("stdout contains ANSI escapes for a non-TTY: %q", res.stdout)
	}
}

func TestExtractExplicitOutput(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract", "document.pdf", "notes.md")
	requireSuccess(t, res)
	if got := fake.extractCalls[0].OutputPath; got != "notes.md" {
		t.Errorf("OutputPath = %q, want notes.md", got)
	}
}

func TestFormatSelection(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want core.Format
	}{
		{"default", []string{"extract", "document.pdf"}, core.FormatInlineMarkdown},
		{"inline markdown", []string{"extract", "--inline-markdown", "document.pdf"}, core.FormatInlineMarkdown},
		{"standalone markdown", []string{"extract", "--standalone-markdown", "document.pdf"}, core.FormatStandaloneMarkdown},
		{"standalone html", []string{"extract", "--standalone-html", "document.pdf"}, core.FormatStandaloneHTML},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeServices()
			res := runCLI(t, fake, "", test.args...)
			requireSuccess(t, res)
			if len(fake.extractCalls) != 1 {
				t.Fatalf("extract calls = %d, want 1", len(fake.extractCalls))
			}
			if got := fake.extractCalls[0].Format; got != test.want {
				t.Errorf("Format = %v, want %v", got, test.want)
			}
		})
	}
}

func TestFormatConflict(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract", "--inline-markdown", "--standalone-html", "document.pdf")
	requireFailure(t, res, "--inline-markdown")
	if !strings.Contains(strings.ToLower(res.stderr), "--standalone-html") {
		t.Errorf("stderr = %q, want both conflicting flags", res.stderr)
	}
	if len(fake.extractCalls) != 0 {
		t.Errorf("extract calls = %d, want 0", len(fake.extractCalls))
	}
}

func TestBoundedBoxesResolution(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"default", nil, true},
		{"explicitly enabled", []string{"--extract-bounded-boxes"}, true},
		{"explicitly enabled as false", []string{"--extract-bounded-boxes=false"}, false},
		{"disabled", []string{"--no-extract-bounded-boxes"}, false},
		{"disabled flag set false", []string{"--no-extract-bounded-boxes=false"}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeServices()
			args := append([]string{"extract"}, append(append([]string{}, test.args...), "document.pdf")...)
			res := runCLI(t, fake, "", args...)
			requireSuccess(t, res)
			if len(fake.extractCalls) != 1 {
				t.Fatalf("extract calls = %d, want 1", len(fake.extractCalls))
			}
			if got := fake.extractCalls[0].IncludeBlocks; got != test.want {
				t.Errorf("IncludeBlocks = %v, want %v", got, test.want)
			}
		})
	}
}

func TestBoundedBoxesConflict(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract", "--extract-bounded-boxes", "--no-extract-bounded-boxes", "document.pdf")
	requireFailure(t, res, "--extract-bounded-boxes")
	if !strings.Contains(strings.ToLower(res.stderr), "--no-extract-bounded-boxes") {
		t.Errorf("stderr = %q, want both conflicting flags", res.stderr)
	}
	if len(fake.extractCalls) != 0 {
		t.Errorf("extract calls = %d, want 0", len(fake.extractCalls))
	}
}

func TestExtractionAndConfidenceOptions(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract", "--extract", " Header , FOOTER ", "--confidence-scores", "word", "--pages", "1-4,6-7", "--model", "mistral-ocr-4-0", "document.pdf")
	requireSuccess(t, res)
	req := fake.extractCalls[0]
	if want := core.ExtractHeaders | core.ExtractFooters; req.Extraction != want {
		t.Errorf("Extraction = %v, want %v", req.Extraction, want)
	}
	if req.Confidence != core.ConfidenceWord {
		t.Errorf("Confidence = %v, want word", req.Confidence)
	}
	if want := []int{0, 1, 2, 3, 5, 6}; !equalInts(req.Pages, want) {
		t.Errorf("Pages = %v, want %v", req.Pages, want)
	}
	if req.Model != "mistral-ocr-4-0" {
		t.Errorf("Model = %q, want mistral-ocr-4-0", req.Model)
	}
}

func TestExtractEmptyMeansNone(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract", "--extract=", "document.pdf")
	requireSuccess(t, res)
	if got := fake.extractCalls[0].Extraction; got != 0 {
		t.Errorf("Extraction = %v, want none", got)
	}
}

func TestInvalidOptionValues(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"confidence", []string{"extract", "--confidence-scores", "loud", "document.pdf"}, "--confidence-scores"},
		{"extract", []string{"extract", "--extract", "tables", "document.pdf"}, "--extract"},
		{"pages", []string{"extract", "--pages", "0", "document.pdf"}, "--pages"},
		{"model", []string{"extract", "--model=", "document.pdf"}, "--model"},
		{"too many args", []string{"extract", "a.pdf", "b.md", "c.html"}, "too many arguments"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := newFakeServices()
			res := runCLI(t, fake, "", test.args...)
			requireFailure(t, res, test.want)
			if len(fake.extractCalls) != 0 {
				t.Errorf("extract calls = %d, want 0", len(fake.extractCalls))
			}
		})
	}
}

func TestExtractSuccessPrintsBothArtifacts(t *testing.T) {
	fake := newFakeServices()
	fake.extractResult = app.ExtractResult{
		OutputPath:     "/tmp/document.md",
		AssetDir:       "/tmp/document_images",
		ConfidencePath: "/tmp/document.confidence.json",
	}
	res := runCLI(t, fake, "", "extract", "document.pdf")
	requireSuccess(t, res)
	want := "✓ /tmp/document.md\n✓ /tmp/document.confidence.json\n"
	if res.stdout != want {
		t.Errorf("stdout = %q, want %q", res.stdout, want)
	}
	if strings.Contains(res.stdout, "document_images") {
		t.Errorf("stdout mentions the asset directory: %q", res.stdout)
	}
}

func TestExtractErrorHasNoSuccessLine(t *testing.T) {
	fake := newFakeServices()
	fake.extractErr = errors.New("invalid API key")
	res := runCLI(t, fake, "", "extract", "document.pdf")
	requireFailure(t, res, "invalid API key")
	if strings.Contains(res.stdout, "✓") {
		t.Errorf("stdout contains a success line on failure: %q", res.stdout)
	}
}

func TestBareInvocationShowsHelp(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "")
	requireSuccess(t, res)
	if len(fake.extractCalls) != 0 {
		t.Errorf("extract calls = %d, want 0", len(fake.extractCalls))
	}
	help := strings.ToLower(res.stdout)
	for _, want := range []string{"mistral-cli", "usage", "examples", "flags", "commands"} {
		if !strings.Contains(help, want) {
			t.Errorf("help output does not contain %q:\n%s", want, res.stdout)
		}
	}
}

func TestHelpOutputIsFlushLeft(t *testing.T) {
	for _, args := range [][]string{{}, {"--help"}, {"help"}, {"extract", "--help"}, {"login", "--help"}} {
		res := runCLI(t, newFakeServices(), "", args...)
		requireSuccess(t, res)
		for i, line := range strings.Split(res.stdout, "\n") {
			if line != strings.TrimLeft(line, " \t") {
				t.Errorf("%v: help line %d is indented: %q", args, i+1, line)
			}
		}
	}
}

func TestHelpKeepsIntentionalContentIndentation(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "completion", "--help")
	requireSuccess(t, res)
	if !strings.Contains(res.stdout, "\n  source <(mistral-cli completion zsh)\n") {
		t.Errorf("completion help lost its indented example:\n%s", res.stdout)
	}
	if !strings.Contains(res.stdout, "\nUSAGE\n") {
		t.Errorf("completion help section is not flush left:\n%s", res.stdout)
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "--help")
	requireSuccess(t, res)
	wants := []string{
		"mistral-cli [command]",
		"extract",
		"completion",
		"login",
		"logout",
		"--version",
		"--help",
	}
	help := strings.ToLower(res.stdout)
	for _, want := range wants {
		if !strings.Contains(help, strings.ToLower(want)) {
			t.Errorf("help output does not contain %q:\n%s", want, res.stdout)
		}
	}
	for _, unwanted := range []string{"--model", "--standalone-markdown", "--confidence-scores"} {
		if strings.Contains(help, unwanted) {
			t.Errorf("root help output contains extract-only content %q:\n%s", unwanted, res.stdout)
		}
	}
}

func TestExtractHelpListsEveryFlag(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "extract", "--help")
	requireSuccess(t, res)
	wants := []string{
		"[document] [output]",
		"--inline-markdown",
		"--standalone-markdown",
		"--standalone-html",
		"--confidence-scores",
		"--extract",
		"--extract-bounded-boxes",
		"--no-extract-bounded-boxes",
		"--pages",
		"--model",
	}
	help := strings.ToLower(res.stdout)
	for _, want := range wants {
		if !strings.Contains(help, strings.ToLower(want)) {
			t.Errorf("extract help output does not contain %q:\n%s", want, res.stdout)
		}
	}
}

func TestBareDocumentArgumentPointsAtExtract(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "document.pdf")
	requireFailure(t, res, "unknown command")
	if !strings.Contains(res.stderr, "mistral-cli extract document.pdf") {
		t.Errorf("stderr = %q, want a hint to run mistral-cli extract document.pdf", res.stderr)
	}
	if len(fake.extractCalls) != 0 {
		t.Errorf("extract calls = %d, want 0", len(fake.extractCalls))
	}
}

func TestUnknownCommandSuggestsCloseMatch(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "extrac", "document.pdf")
	requireFailure(t, res, "unknown command")
	if !strings.Contains(res.stderr, "Did you mean this?") || !strings.Contains(res.stderr, "extract") {
		t.Errorf("stderr = %q, want an extract suggestion", res.stderr)
	}
}

func TestExtractBareInvocationShowsHelp(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "extract")
	requireSuccess(t, res)
	if len(fake.extractCalls) != 0 {
		t.Errorf("extract calls = %d, want 0", len(fake.extractCalls))
	}
	for _, want := range []string{"usage", "flags"} {
		if !strings.Contains(strings.ToLower(res.stdout), want) {
			t.Errorf("extract help output does not contain %q:\n%s", want, res.stdout)
		}
	}
}

func TestVersionFlag(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "--version")
	requireSuccess(t, res)
	want := "mistral-cli version " + config.Version + "\n"
	if res.stdout != want {
		t.Errorf("stdout = %q, want %q", res.stdout, want)
	}
}

func TestVersionShorthand(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "-v")
	requireSuccess(t, res)
	if !strings.HasPrefix(res.stdout, "mistral-cli version ") {
		t.Errorf("stdout = %q, want the version line", res.stdout)
	}
}

func TestUnknownFlagFails(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "--definitely-not-a-flag")
	requireFailure(t, res, "unknown flag")
}

func TestSubcommandsDoNotInheritExtractFlags(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "key\n", "login", "--pages", "1")
	requireFailure(t, res, "unknown flag")
	if len(fake.loginCalls) != 0 {
		t.Errorf("login calls = %d, want 0", len(fake.loginCalls))
	}
}

func equalInts(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
