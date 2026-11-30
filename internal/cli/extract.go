package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/fredrir/mistral-cli/internal/app"
)

func runExtract(cmd *cobra.Command, extract func(context.Context, app.ExtractRequest) (app.ExtractResult, error), req app.ExtractRequest) error {
	stop := startSpinner(cmd.ErrOrStderr(), "Running OCR…")
	defer stop()

	result, err := extract(cmd.Context(), req)
	stop()
	if err != nil {
		return err
	}

	printSuccess(cmd.OutOrStdout(), result.OutputPath)
	if result.ConfidencePath != "" {
		printSuccess(cmd.OutOrStdout(), result.ConfidencePath)
	}
	return nil
}
