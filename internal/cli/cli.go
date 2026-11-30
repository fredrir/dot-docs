// Package cli wires the Cobra commands to the application services.
package cli

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/fredrir/mistral-cli/internal/app"
	"github.com/fredrir/mistral-cli/internal/auth"
	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/mistral"
	"github.com/fredrir/mistral-cli/internal/render"
	"github.com/fredrir/mistral-cli/internal/storage"
)

// services is the application surface the commands call. Function values keep
// the command tree testable without a network or an OS keychain.
type services struct {
	extract func(context.Context, app.ExtractRequest) (app.ExtractResult, error)
	login   func(context.Context, string) error
	logout  func() error
}

// Execute runs the CLI and returns the process exit code: 0 on success and 1
// when the command fails. Errors are rendered on stderr.
func Execute() int {
	return run(context.Background(), wire(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
}

func run(ctx context.Context, svc services, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cmd := newRootCommand(svc)
	cmd.SetArgs(args)
	cmd.SetIn(stdin)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	cmd.Version = config.Version
	cmd.SetHelpFunc(func(helpCmd *cobra.Command, _ []string) {
		writeHelp(helpCmd.OutOrStdout(), helpCmd)
	})
	if err := cmd.ExecuteContext(ctx); err != nil {
		writeError(stderr, err)
		return 1
	}
	return 0
}

func wire() services {
	baseURL := strings.TrimSpace(os.Getenv(config.BaseURLEnv))
	if baseURL == "" {
		baseURL = config.DefaultBaseURL
	}
	client := mistral.NewClient(baseURL)
	credentials := auth.NewKeyring(config.KeyringService, config.KeyringUser)
	authService := auth.NewService(credentials, client)
	extractor := &app.Extractor{
		Client:      client,
		Credentials: authService,
		Renderers:   render.Renderers(),
		Storage:     storage.New(),
	}
	return services{
		extract: extractor.Extract,
		login:   authService.Login,
		logout:  authService.Logout,
	}
}
