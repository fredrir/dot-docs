package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"charm.land/huh/v2"
	"github.com/spf13/cobra"

	"github.com/fredrir/mistral-cli/internal/core"
)

func newLoginCommand(svc services) *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Verify and store a Mistral API key",
		Long: `Verify an API key against the Mistral API and store it in the operating system keychain.

The key is saved only after the API accepts it, so a failed login leaves any existing key untouched. On a terminal the key is entered without echo; when stdin is not a terminal the first line of stdin is read instead.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			apiKey, err := readAPIKey(cmd)
			if err != nil {
				return err
			}
			if err := svc.login(cmd.Context(), apiKey); err != nil {
				return err
			}
			printSuccess(cmd.OutOrStdout(), "Successfully authenticated")
			return nil
		},
	}
}

func newLogoutCommand(svc services) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Remove the stored Mistral API key",
		Long: `Remove the API key from the operating system keychain.

Logging out when no key is stored still succeeds. A MISTRAL_API_KEY environment variable is not affected.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := svc.logout(); err != nil {
				return err
			}
			printSuccess(cmd.OutOrStdout(), "Successfully logged out")
			return nil
		},
	}
}

func readAPIKey(cmd *cobra.Command) (string, error) {
	stdin := cmd.InOrStdin()
	if isTerminal(stdin) {
		var apiKey string
		err := huh.NewInput().
			Title("API key").
			Description("The key is stored in your operating system keychain.").
			EchoMode(huh.EchoModePassword).
			Value(&apiKey).
			Validate(func(value string) error {
				if strings.TrimSpace(value) == "" {
					return core.ErrEmptyAPIKey
				}
				return nil
			}).
			Run()
		if err != nil {
			return "", fmt.Errorf("read API key: %w", err)
		}
		return strings.TrimSpace(apiKey), nil
	}

	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("read API key from stdin: %w", err)
	}
	apiKey := strings.TrimSpace(line)
	if apiKey == "" {
		return "", fmt.Errorf("%w: provide it on stdin or run interactively", core.ErrEmptyAPIKey)
	}
	return apiKey, nil
}
