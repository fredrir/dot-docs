package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

const completionLong = `Generate a completion script for your shell and write it to stdout.

Load it for the current session:

  source <(mistral-cli completion zsh)
  source <(mistral-cli completion bash)
  mistral-cli completion fish | source
  mistral-cli completion powershell | Out-String | Invoke-Expression

For a permanent zsh install, write the script to a directory on $fpath:

  mistral-cli completion zsh > "${fpath[1]}/_mistral-cli"

then start a new shell or run compinit.`

func completionShells() []cobra.Completion {
	return []cobra.Completion{"bash", "zsh", "fish", "powershell"}
}

func newCompletionCommand() *cobra.Command {
	return &cobra.Command{
		Use:       "completion [bash|zsh|fish|powershell]",
		Short:     "Generate a shell completion script",
		Long:      completionLong,
		ValidArgs: completionShells(),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 1 {
				return fmt.Errorf("too many arguments: want one shell, got %d", len(args))
			}
			if len(args) == 1 && !isCompletionShell(args[0]) {
				return fmt.Errorf("unsupported shell %q: want bash, zsh, fish or powershell", args[0])
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			root := cmd.Root()
			stdout := cmd.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(stdout, true)
			case "zsh":
				return root.GenZshCompletion(stdout)
			case "fish":
				return root.GenFishCompletion(stdout, true)
			case "powershell":
				return root.GenPowerShellCompletionWithDesc(stdout)
			default:
				return fmt.Errorf("unsupported shell %q: want bash, zsh, fish or powershell", args[0])
			}
		},
	}
}

func isCompletionShell(shell string) bool {
	for _, known := range completionShells() {
		if shell == known {
			return true
		}
	}
	return false
}

func completeModel(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	completions := make([]cobra.Completion, 0, len(config.KnownOCRModels))
	for _, model := range config.KnownOCRModels {
		completions = append(completions, cobra.CompletionWithDesc(model, modelDescription(model)))
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func modelDescription(model string) string {
	switch model {
	case "mistral-ocr-latest":
		return "default alias for the newest OCR model"
	case "mistral-ocr-4-1":
		return "OCR 4.1"
	case "mistral-ocr-4-0":
		return "OCR 4.0"
	case "mistral-ocr-2512":
		return "December 2025 OCR release"
	default:
		return "OCR model"
	}
}

func completeConfidence(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return []cobra.Completion{
		cobra.CompletionWithDesc("none", "no confidence sidecar"),
		cobra.CompletionWithDesc("page", "page averages and minimums"),
		cobra.CompletionWithDesc("block", "per-block confidence"),
		cobra.CompletionWithDesc("word", "per-word confidence"),
	}, cobra.ShellCompDirectiveNoFileComp
}

func completeExtract(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	head, partial := "", toComplete
	if comma := strings.LastIndex(toComplete, ","); comma >= 0 {
		head, partial = toComplete[:comma+1], toComplete[comma+1:]
	}

	chosen := make(map[string]bool)
	for _, item := range strings.Split(head, ",") {
		if item = strings.ToLower(strings.TrimSpace(item)); item != "" {
			chosen[item] = true
		}
	}

	values := []string{"images", "header", "footer"}
	completions := make([]cobra.Completion, 0, len(values))
	for _, value := range values {
		if chosen[value] || !strings.HasPrefix(value, strings.ToLower(partial)) {
			continue
		}
		completions = append(completions, head+value)
	}
	return completions, cobra.ShellCompDirectiveNoFileComp
}

func completePages(_ *cobra.Command, _ []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveNoFileComp
}

func completeExtractArgs(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveDefault
	}
	extensions := core.SupportedExtensions()
	completions := make([]cobra.Completion, 0, len(extensions))
	for _, extension := range extensions {
		completions = append(completions, strings.TrimPrefix(extension, "."))
	}
	return completions, cobra.ShellCompDirectiveFilterFileExt
}
