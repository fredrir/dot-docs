package auth

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"

	"github.com/fredrir/dot-docs/internal/config"
	"github.com/fredrir/dot-docs/internal/core"
)

type keyringStore struct {
	service string
	user    string
}

var _ core.CredentialStore = (*keyringStore)(nil)

func NewKeyring(service, user string) core.CredentialStore {
	return &keyringStore{service: service, user: user}
}

func (s *keyringStore) Set(apiKey string) error {
	if err := keyring.Set(s.service, s.user, apiKey); err != nil {
		return keyringError("store", err)
	}
	return nil
}

func (s *keyringStore) Get() (string, error) {
	apiKey, err := keyring.Get(s.service, s.user)
	switch {
	case errors.Is(err, keyring.ErrNotFound):
		return "", fmt.Errorf("%w: no API key in the OS keyring", core.ErrNotLoggedIn)
	case err != nil:
		return "", keyringError("read", err)
	case apiKey == "":
		return "", fmt.Errorf("%w: the stored API key is empty", core.ErrNotLoggedIn)
	}
	return apiKey, nil
}

func (s *keyringStore) Delete() error {
	err := keyring.Delete(s.service, s.user)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return keyringError("delete", err)
	}
	return nil
}

func keyringError(action string, err error) error {
	return fmt.Errorf("cannot %s the API key in the OS keyring: %w; set %s to bypass the keyring",
		action, err, config.APIKeyEnv)
}
