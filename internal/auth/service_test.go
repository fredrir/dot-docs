package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

// fakeStore is a CredentialStore with observable calls and injectable errors.
type fakeStore struct {
	key       string
	present   bool
	getErr    error
	setErr    error
	deleteErr error
	getCalls  int
	setCalls  int
	delCalls  int
}

func (f *fakeStore) Set(apiKey string) error {
	f.setCalls++
	if f.setErr != nil {
		return f.setErr
	}
	f.key, f.present = apiKey, true
	return nil
}

func (f *fakeStore) Get() (string, error) {
	f.getCalls++
	if f.getErr != nil {
		return "", f.getErr
	}
	if !f.present {
		return "", core.ErrNotLoggedIn
	}
	return f.key, nil
}

func (f *fakeStore) Delete() error {
	f.delCalls++
	if f.deleteErr != nil {
		return f.deleteErr
	}
	f.key, f.present = "", false
	return nil
}

// fakeVerifier records the verified key and returns an injectable error.
type fakeVerifier struct {
	err   error
	calls int
	key   string
}

func (f *fakeVerifier) VerifyKey(ctx context.Context, apiKey string) error {
	f.calls++
	f.key = apiKey
	return f.err
}

func TestLoginRejectsEmptyKey(t *testing.T) {
	store := &fakeStore{key: "old-key", present: true}
	verifier := &fakeVerifier{}
	service := NewService(store, verifier)

	for _, input := range []string{"", "   \t\n"} {
		err := service.Login(context.Background(), input)
		if !errors.Is(err, core.ErrEmptyAPIKey) {
			t.Fatalf("Login(%q): error = %v, want ErrEmptyAPIKey", input, err)
		}
	}
	if verifier.calls != 0 {
		t.Errorf("verifier calls = %d, want 0 for empty input", verifier.calls)
	}
	if store.setCalls != 0 {
		t.Errorf("store Set calls = %d, want 0 for empty input", store.setCalls)
	}
	if store.key != "old-key" || !store.present {
		t.Errorf("stored key = %q (present %v), want the old key intact", store.key, store.present)
	}
}

func TestLoginVerifiesBeforeReplacingKey(t *testing.T) {
	rejected := errors.New("401 invalid api key")
	store := &fakeStore{key: "old-key", present: true}
	verifier := &fakeVerifier{err: rejected}
	service := NewService(store, verifier)

	err := service.Login(context.Background(), "new-key")
	if !errors.Is(err, rejected) {
		t.Fatalf("Login: error = %v, want the verifier error wrapped", err)
	}
	if !strings.Contains(err.Error(), "verify API key") {
		t.Errorf("Login error = %q, want a %q prefix", err, "verify API key")
	}
	if verifier.key != "new-key" {
		t.Errorf("verified key = %q, want %q", verifier.key, "new-key")
	}
	if store.setCalls != 0 {
		t.Errorf("store Set calls = %d, want 0 after failed verification", store.setCalls)
	}
	if store.key != "old-key" || !store.present {
		t.Errorf("stored key = %q (present %v), want the old key intact", store.key, store.present)
	}
}

func TestLoginStoresVerifiedKey(t *testing.T) {
	store := &fakeStore{key: "old-key", present: true}
	verifier := &fakeVerifier{}
	service := NewService(store, verifier)

	if err := service.Login(context.Background(), "  new-key \n"); err != nil {
		t.Fatalf("Login: %v", err)
	}
	if verifier.key != "new-key" {
		t.Errorf("verified key = %q, want trimmed %q", verifier.key, "new-key")
	}
	if store.key != "new-key" || !store.present {
		t.Errorf("stored key = %q (present %v), want the verified key", store.key, store.present)
	}
	if store.setCalls != 1 {
		t.Errorf("store Set calls = %d, want 1", store.setCalls)
	}
}

func TestLoginStoreFailureIsWrapped(t *testing.T) {
	cause := errors.New("keyring locked")
	store := &fakeStore{setErr: cause}
	service := NewService(store, &fakeVerifier{})

	err := service.Login(context.Background(), "key")
	if !errors.Is(err, cause) {
		t.Fatalf("Login: error = %v, want the store error wrapped", err)
	}
	if !strings.Contains(err.Error(), "store API key") {
		t.Errorf("Login error = %q, want a %q prefix", err, "store API key")
	}
}

func TestLogout(t *testing.T) {
	store := &fakeStore{key: "key", present: true}
	service := NewService(store, &fakeVerifier{})

	if err := service.Logout(); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if store.present {
		t.Error("key still present after Logout")
	}
	if err := service.Logout(); err != nil {
		t.Fatalf("Logout (already logged out): %v", err)
	}
	if store.delCalls != 2 {
		t.Errorf("store Delete calls = %d, want 2", store.delCalls)
	}
}

func TestLogoutErrorIsWrapped(t *testing.T) {
	cause := errors.New("keyring unavailable")
	store := &fakeStore{deleteErr: cause}
	service := NewService(store, &fakeVerifier{})

	if err := service.Logout(); !errors.Is(err, cause) {
		t.Fatalf("Logout: error = %v, want the store error wrapped", err)
	}
}

func TestAPIKeyEnvironmentWins(t *testing.T) {
	t.Setenv(config.APIKeyEnv, "  env-key  ")
	store := &fakeStore{key: "stored-key", present: true}
	service := NewService(store, &fakeVerifier{})

	got, err := service.APIKey(context.Background())
	if err != nil {
		t.Fatalf("APIKey: %v", err)
	}
	if got != "env-key" {
		t.Errorf("APIKey = %q, want trimmed %q", got, "env-key")
	}
	if store.getCalls != 0 {
		t.Errorf("store Get calls = %d, want 0 when the environment supplies a key", store.getCalls)
	}
}

func TestAPIKeyFallsBackToStore(t *testing.T) {
	t.Setenv(config.APIKeyEnv, "   ")
	store := &fakeStore{key: "stored-key", present: true}
	service := NewService(store, &fakeVerifier{})

	got, err := service.APIKey(context.Background())
	if err != nil {
		t.Fatalf("APIKey: %v", err)
	}
	if got != "stored-key" {
		t.Errorf("APIKey = %q, want %q", got, "stored-key")
	}
	if store.getCalls != 1 {
		t.Errorf("store Get calls = %d, want 1", store.getCalls)
	}
}

func TestAPIKeyNotLoggedInGuidance(t *testing.T) {
	t.Setenv(config.APIKeyEnv, "")
	service := NewService(&fakeStore{}, &fakeVerifier{})

	_, err := service.APIKey(context.Background())
	if !errors.Is(err, core.ErrNotLoggedIn) {
		t.Fatalf("APIKey: error = %v, want ErrNotLoggedIn", err)
	}
	for _, want := range []string{"mistral-cli login", config.APIKeyEnv} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("APIKey error = %q, want guidance mentioning %q", err, want)
		}
	}
}

func TestAPIKeyEmptyStoredValueIsNotLoggedIn(t *testing.T) {
	t.Setenv(config.APIKeyEnv, "")
	service := NewService(&fakeStore{key: "  ", present: true}, &fakeVerifier{})

	if _, err := service.APIKey(context.Background()); !errors.Is(err, core.ErrNotLoggedIn) {
		t.Fatalf("APIKey with blank stored key: error = %v, want ErrNotLoggedIn", err)
	}
}

func TestAPIKeyStoreErrorIsWrapped(t *testing.T) {
	t.Setenv(config.APIKeyEnv, "")
	cause := errors.New("keyring unavailable")
	service := NewService(&fakeStore{getErr: cause}, &fakeVerifier{})

	_, err := service.APIKey(context.Background())
	if !errors.Is(err, cause) {
		t.Fatalf("APIKey: error = %v, want the store error wrapped", err)
	}
	if errors.Is(err, core.ErrNotLoggedIn) {
		t.Error("unavailable store must not be reported as not logged in")
	}
}
