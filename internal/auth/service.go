package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/fredrir/dot-docs/internal/config"
	"github.com/fredrir/dot-docs/internal/core"
)

type Service struct {
	store    core.CredentialStore
	verifier core.KeyVerifier
}

var _ core.CredentialProvider = (*Service)(nil)

func NewService(store core.CredentialStore, verifier core.KeyVerifier) *Service {
	return &Service{store: store, verifier: verifier}
}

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

func (s *Service) Logout() error {
	if err := s.store.Delete(); err != nil {
		return fmt.Errorf("remove stored API key: %w", err)
	}
	return nil
}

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

func notLoggedInError(cause error) error {
	return fmt.Errorf("%w: run `dot-docs login` or set %s", cause, config.APIKeyEnv)
}
