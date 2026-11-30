package cli

import (
	"errors"
	"strings"
	"testing"
)

func TestLoginReadsAndTrimsStdin(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "  sk-test-123  \n", "login")
	requireSuccess(t, res)
	if len(fake.loginCalls) != 1 || fake.loginCalls[0] != "sk-test-123" {
		t.Fatalf("login calls = %v, want [sk-test-123]", fake.loginCalls)
	}
	if res.stdout != "✓ Successfully authenticated\n" {
		t.Errorf("stdout = %q, want the success line", res.stdout)
	}
}

func TestLoginReadsLineWithoutTrailingNewline(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "sk-last-line", "login")
	requireSuccess(t, res)
	if len(fake.loginCalls) != 1 || fake.loginCalls[0] != "sk-last-line" {
		t.Fatalf("login calls = %v, want [sk-last-line]", fake.loginCalls)
	}
}

func TestLoginReadsOnlyOneLine(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "sk-first\nsk-second\n", "login")
	requireSuccess(t, res)
	if len(fake.loginCalls) != 1 || fake.loginCalls[0] != "sk-first" {
		t.Fatalf("login calls = %v, want [sk-first]", fake.loginCalls)
	}
}

func TestLoginRejectsEmptyStdin(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, " \n", "login")
	requireFailure(t, res, "empty API key")
	if len(fake.loginCalls) != 0 {
		t.Errorf("login calls = %d, want 0", len(fake.loginCalls))
	}
	if strings.Contains(res.stdout, "✓") {
		t.Errorf("stdout contains a success line: %q", res.stdout)
	}
}

func TestLoginErrorHasNoSuccessLine(t *testing.T) {
	fake := newFakeServices()
	fake.loginErr = errors.New("verify API key: invalid API key")
	res := runCLI(t, fake, "sk-bad\n", "login")
	requireFailure(t, res, "invalid API key")
	if strings.Contains(res.stdout, "✓") {
		t.Errorf("stdout contains a success line: %q", res.stdout)
	}
}

func TestLogout(t *testing.T) {
	fake := newFakeServices()
	res := runCLI(t, fake, "", "logout")
	requireSuccess(t, res)
	if fake.logoutCalls != 1 {
		t.Errorf("logout calls = %d, want 1", fake.logoutCalls)
	}
	if res.stdout != "✓ Successfully logged out\n" {
		t.Errorf("stdout = %q, want the success line", res.stdout)
	}
}

func TestLogoutErrorHasNoSuccessLine(t *testing.T) {
	fake := newFakeServices()
	fake.logoutErr = errors.New("cannot delete the API key in the OS keyring")
	res := runCLI(t, fake, "", "logout")
	requireFailure(t, res, "cannot delete the API key")
	if strings.Contains(res.stdout, "✓") {
		t.Errorf("stdout contains a success line: %q", res.stdout)
	}
}
