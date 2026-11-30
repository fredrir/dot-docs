package auth

import (
	"errors"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// newTestKeyring installs the in-memory keyring mock and returns a store using
// the production service/user pair. Tests using it must not run in parallel:
// keyring.MockInit replaces a process-wide provider.
func newTestKeyring(t *testing.T) core.CredentialStore {
	t.Helper()
	keyring.MockInit()
	return NewKeyring(config.KeyringService, config.KeyringUser)
}

func TestKeyringSetGetDelete(t *testing.T) {
	store := newTestKeyring(t)

	if err := store.Set("first-key"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err := store.Get()
	if err != nil {
		t.Fatalf("Get after Set: %v", err)
	}
	if got != "first-key" {
		t.Fatalf("Get = %q, want %q", got, "first-key")
	}

	// Set replaces the previous secret instead of adding another one.
	if err := store.Set("second-key"); err != nil {
		t.Fatalf("Set (replace): %v", err)
	}
	if got, err = store.Get(); err != nil || got != "second-key" {
		t.Fatalf("Get after replace = %q, %v; want %q, nil", got, err, "second-key")
	}

	if err := store.Delete(); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.Get(); !errors.Is(err, core.ErrNotLoggedIn) {
		t.Fatalf("Get after Delete: error = %v, want ErrNotLoggedIn", err)
	}
}

func TestKeyringMissingKey(t *testing.T) {
	store := newTestKeyring(t)

	_, err := store.Get()
	if !errors.Is(err, core.ErrNotLoggedIn) {
		t.Fatalf("Get on empty keyring: error = %v, want ErrNotLoggedIn", err)
	}
}

func TestKeyringEmptySecretIsNotLoggedIn(t *testing.T) {
	store := newTestKeyring(t)

	// A provider that stores an empty password must not count as a login.
	if err := keyring.Set(config.KeyringService, config.KeyringUser, ""); err != nil {
		t.Fatalf("seed empty secret: %v", err)
	}
	if _, err := store.Get(); !errors.Is(err, core.ErrNotLoggedIn) {
		t.Fatalf("Get with empty secret: error = %v, want ErrNotLoggedIn", err)
	}
}

func TestKeyringDeleteIsIdempotent(t *testing.T) {
	store := newTestKeyring(t)

	// Nothing stored yet: deletion still succeeds.
	if err := store.Delete(); err != nil {
		t.Fatalf("Delete on empty keyring: %v", err)
	}
	if err := store.Set("key"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	for i := 0; i < 2; i++ {
		if err := store.Delete(); err != nil {
			t.Fatalf("Delete #%d: %v", i+1, err)
		}
	}
}

func TestKeyringUnavailableIsActionable(t *testing.T) {
	cause := errors.New("dbus: connection refused")
	keyring.MockInitWithError(cause)
	store := NewKeyring(config.KeyringService, config.KeyringUser)

	_, err := store.Get()
	if err == nil {
		t.Fatal("Get with unavailable keyring: error = nil")
	}
	if !errors.Is(err, cause) {
		t.Errorf("Get error does not wrap the provider error: %v", err)
	}
	if errors.Is(err, core.ErrNotLoggedIn) {
		t.Errorf("unavailable keyring must not look like missing credentials: %v", err)
	}
	if !strings.Contains(err.Error(), config.APIKeyEnv) {
		t.Errorf("Get error = %q, want a hint mentioning %s", err, config.APIKeyEnv)
	}

	if err := store.Set("key"); err == nil || !strings.Contains(err.Error(), config.APIKeyEnv) {
		t.Errorf("Set error = %v, want an actionable error mentioning %s", err, config.APIKeyEnv)
	}
	if err := store.Delete(); err == nil || !errors.Is(err, cause) {
		t.Errorf("Delete error = %v, want the provider error wrapped", err)
	}
}
