package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

const rootExample = `dot-docs extract document.pdf
dot-docs extract document.pdf notes.md
dot-docs extract --pages 1-4,6-7 document.pdf
dot-docs login
dot-docs --version`

func newRootCommand(svc services) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "dot-docs",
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
// error, pointing people who still run "dot-docs document.pdf" at the
// extract subcommand.
func validateRootArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	unknown := args[0]
	if suggestions := cmd.SuggestionsFor(unknown); len(suggestions) > 0 {
		return fmt.Errorf("unknown command %q for %q\n\nDid you mean this?\n\t%s", unknown, cmd.CommandPath(), strings.Join(suggestions, "\n\t"))
	}
	return fmt.Errorf("unknown command %q for %q: to extract a document run %q", unknown, cmd.CommandPath(), "dot-docs extract "+unknown)
}
