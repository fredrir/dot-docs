package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// Service manages the stored API key and resolves the key used for requests.
type Service struct {
	store    core.CredentialStore
	verifier core.KeyVerifier
}

var _ core.CredentialProvider = (*Service)(nil)

// NewService wires the credential store and the verifier used by Login.
func NewService(store core.CredentialStore, verifier core.KeyVerifier) *Service {
	return &Service{store: store, verifier: verifier}
}

// Login verifies apiKey against the API and only then replaces the stored key.
// A rejected or empty key leaves any existing login untouched.
func (s *Service) Login(ctx context.Context, apiKey string) error {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return core.ErrEmptyAPIKey
	}
	if err := s.verifier.VerifyKey(ctx, apiKey); err != nil {
		return fmt.Errorf("verify API key: %w", err)
	}
	if err := s.store.Set(apiKey); err != nil {
		return fmt.Errorf("store API key: %w", err)
	}
	return nil
}

// Logout removes the stored key. It succeeds when no key is stored.
func (s *Service) Logout() error {
	if err := s.store.Delete(); err != nil {
		return fmt.Errorf("remove stored API key: %w", err)
	}
	return nil
}

// APIKey returns the key to use for a request. A key in MISTRAL_API_KEY wins
// over the credential store; the store is only read when the environment is
// empty.
func (s *Service) APIKey(ctx context.Context) (string, error) {
	if apiKey := strings.TrimSpace(os.Getenv(config.APIKeyEnv)); apiKey != "" {
		return apiKey, nil
	}
	apiKey, err := s.store.Get()
	switch {
	case errors.Is(err, core.ErrNotLoggedIn):
		return "", notLoggedInError(err)
	case err != nil:
		return "", fmt.Errorf("read API key: %w", err)
	case strings.TrimSpace(apiKey) == "":
		return "", notLoggedInError(core.ErrNotLoggedIn)
	}
	return strings.TrimSpace(apiKey), nil
}

// notLoggedInError tells the user how to provide a key while keeping the
// underlying cause in the error chain.
func notLoggedInError(cause error) error {
	return fmt.Errorf("%w: run `mistral-cli login` or set %s", cause, config.APIKeyEnv)
}
