package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

const rootExample = `mistral-cli extract document.pdf
mistral-cli extract document.pdf notes.md
mistral-cli extract --pages 1-4,6-7 document.pdf
mistral-cli login
mistral-cli --version`

func newRootCommand(svc services) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "mistral-cli",
		Short:   "Convert documents to Markdown with Mistral OCR",
		Long:    `Convert local PDFs, Office documents and images to Markdown or HTML with Mistral OCR.`,
		Example: rootExample,
		Args:    validateRootArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(
		newExtractCommand(svc),
		newLoginCommand(svc),
		newLogoutCommand(svc),
		newCompletionCommand(),
	)
	return cmd
}

// validateRootArgs turns stray positional arguments into an unknown-command
// error, pointing people who still run "mistral-cli document.pdf" at the
// extract subcommand.
func validateRootArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	unknown := args[0]
	if suggestions := cmd.SuggestionsFor(unknown); len(suggestions) > 0 {
		return fmt.Errorf("unknown command %q for %q\n\nDid you mean this?\n\t%s", unknown, cmd.CommandPath(), strings.Join(suggestions, "\n\t"))
	}
	return fmt.Errorf("unknown command %q for %q: to extract a document run %q", unknown, cmd.CommandPath(), "mistral-cli extract "+unknown)
}
