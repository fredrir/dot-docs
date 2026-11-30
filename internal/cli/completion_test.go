package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

func TestCompletionScripts(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		t.Run(shell, func(t *testing.T) {
			res := runCLI(t, newFakeServices(), "", "completion", shell)
			requireSuccess(t, res)
			if res.stdout == "" {
				t.Fatal("completion script is empty")
			}
		})
	}
}

func TestZshCompletionScript(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "completion", "zsh")
	requireSuccess(t, res)
	for _, want := range []string{"#compdef mistral-cli", "_mistral-cli", "mistral-cli"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("zsh script does not contain %q", want)
		}
	}
}

func TestCompletionHelpShowsInstallInstructions(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "completion", "--help")
	requireSuccess(t, res)
	for _, want := range []string{
		"source <(mistral-cli completion zsh)",
		`"${fpath[1]}/_mistral-cli"`,
		"compinit",
	} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("completion help does not contain %q:\n%s", want, res.stdout)
		}
	}
}

func TestCompletionRejectsUnknownShell(t *testing.T) {
	res := runCLI(t, newFakeServices(), "", "completion", "tcsh")
	requireFailure(t, res, `unsupported shell "tcsh"`)
}

func TestModelCompletion(t *testing.T) {
	choices, directive := completeModel(nil, nil, "")
	if directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("directive = %v, want NoFileComp", directive)
	}
	if len(choices) != len(config.KnownOCRModels) {
		t.Fatalf("choices = %d, want %d", len(choices), len(config.KnownOCRModels))
	}
	for i, choice := range choices {
		if !strings.HasPrefix(choice, config.KnownOCRModels[i]+"\t") {
			t.Errorf("choice %d = %q, want a description for %q", i, choice, config.KnownOCRModels[i])
		}
	}
}

func TestConfidenceCompletion(t *testing.T) {
	choices, directive := completeConfidence(nil, nil, "")
	if directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("directive = %v, want NoFileComp", directive)
	}
	want := []string{"none", "page", "block", "word"}
	if len(choices) != len(want) {
		t.Fatalf("choices = %v, want %v", choices, want)
	}
	for i, choice := range choices {
		if !strings.HasPrefix(choice, want[i]+"\t") {
			t.Errorf("choice %d = %q, want %q", i, choice, want[i])
		}
	}
}

func TestExtractCompletionIsCommaAware(t *testing.T) {
	tests := []struct {
		name       string
		toComplete string
		want       []string
	}{
		{"empty", "", []string{"images", "header", "footer"}},
		{"prefix", "i", []string{"images"}},
		{"second value", "images,h", []string{"images,header"}},
		{"trailing comma", "images,", []string{"images,header", "images,footer"}},
		{"all chosen", "images,header,footer,", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			choices, directive := completeExtract(nil, nil, test.toComplete)
			if directive != cobra.ShellCompDirectiveNoFileComp {
				t.Errorf("directive = %v, want NoFileComp", directive)
			}
			if len(choices) != len(test.want) {
				t.Fatalf("choices = %v, want %v", choices, test.want)
			}
			for i, choice := range choices {
				if choice != test.want[i] {
					t.Errorf("choice %d = %q, want %q", i, choice, test.want[i])
				}
			}
		})
	}
}

func TestPagesCompletionDisablesFileCompletion(t *testing.T) {
	choices, directive := completePages(nil, nil, "")
	if choices != nil {
		t.Errorf("choices = %v, want nil", choices)
	}
	if directive != cobra.ShellCompDirectiveNoFileComp {
		t.Errorf("directive = %v, want NoFileComp", directive)
	}
}

func TestExtractArgCompletion(t *testing.T) {
	choices, directive := completeExtractArgs(nil, nil, "")
	if directive != cobra.ShellCompDirectiveFilterFileExt {
		t.Errorf("directive = %v, want FilterFileExt", directive)
	}
	extensions := core.SupportedExtensions()
	if len(choices) != len(extensions) {
		t.Fatalf("choices = %v, want %d extensions", choices, len(extensions))
	}
	for i, choice := range choices {
		if strings.HasPrefix(choice, ".") {
			t.Errorf("extension %q still has a leading dot", choice)
		}
		if choice != strings.TrimPrefix(extensions[i], ".") {
			t.Errorf("extension %d = %q, want %q", i, choice, strings.TrimPrefix(extensions[i], "."))
		}
	}

	choices, directive = completeExtractArgs(nil, []string{"document.pdf"}, "")
	if choices != nil {
		t.Errorf("second-arg choices = %v, want nil", choices)
	}
	if directive != cobra.ShellCompDirectiveDefault {
		t.Errorf("second-arg directive = %v, want Default", directive)
	}
}

func TestFlagCompletionsAreRegistered(t *testing.T) {
	cmd := newExtractCommand(newFakeServices().services())
	for _, name := range []string{"model", "confidence-scores", "extract", "pages"} {
		if _, ok := cmd.GetFlagCompletionFunc(name); !ok {
			t.Errorf("no completion registered for --%s", name)
		}
	}
}
