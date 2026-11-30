// Package auth stores, verifies and resolves the Mistral API key.
package auth

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// keyringStore keeps the API key in the OS native credential store (macOS
// Keychain, Windows Credential Manager, Secret Service on Linux).
type keyringStore struct {
	service string
	user    string
}

var _ core.CredentialStore = (*keyringStore)(nil)

// NewKeyring returns a CredentialStore backed by the OS credential store. The
// service and user address the single stored secret; callers normally pass
// config.KeyringService and config.KeyringUser.
func NewKeyring(service, user string) core.CredentialStore {
	return &keyringStore{service: service, user: user}
}

// Set stores apiKey, replacing any previous value.
func (s *keyringStore) Set(apiKey string) error {
	if err := keyring.Set(s.service, s.user, apiKey); err != nil {
		return keyringError("store", err)
	}
	return nil
}

// Get returns the stored key. An absent or empty secret is reported as
// core.ErrNotLoggedIn so callers can tell "not logged in" apart from a broken
// credential store.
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

// Delete removes the stored key. Deleting a key that is not stored succeeds.
func (s *keyringStore) Delete() error {
	err := keyring.Delete(s.service, s.user)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return keyringError("delete", err)
	}
	return nil
}

// keyringError makes an unavailable keyring actionable while keeping the
// original provider error in the chain.
func keyringError(action string, err error) error {
	return fmt.Errorf("cannot %s the API key in the OS keyring: %w; set %s to bypass the keyring",
		action, err, config.APIKeyEnv)
}
