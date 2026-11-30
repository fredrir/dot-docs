package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/fredrir/mistral-cli/internal/app"
)

type fakeServices struct {
	extractCalls  []app.ExtractRequest
	extractResult app.ExtractResult
	extractErr    error

	loginCalls []string
	loginErr   error

	logoutCalls int
	logoutErr   error
}

func newFakeServices() *fakeServices {
	return &fakeServices{
		extractResult: app.ExtractResult{OutputPath: "/tmp/document.md"},
	}
}

func (f *fakeServices) services() services {
	return services{
		extract: func(_ context.Context, req app.ExtractRequest) (app.ExtractResult, error) {
			f.extractCalls = append(f.extractCalls, req)
			return f.extractResult, f.extractErr
		},
		login: func(_ context.Context, apiKey string) error {
			f.loginCalls = append(f.loginCalls, apiKey)
			return f.loginErr
		},
		logout: func() error {
			f.logoutCalls++
			return f.logoutErr
		},
	}
}

type cliResult struct {
	code   int
	stdout string
	stderr string
}

func runCLI(t *testing.T, fake *fakeServices, stdin string, args ...string) cliResult {
	t.Helper()
	t.Setenv("CLICOLOR_FORCE", "0")
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), fake.services(), args, strings.NewReader(stdin), &stdout, &stderr)
	return cliResult{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

func requireSuccess(t *testing.T, res cliResult) {
	t.Helper()
	if res.code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", res.code, res.stderr)
	}
	if res.stderr != "" {
		t.Fatalf("stderr = %q, want empty", res.stderr)
	}
}

func requireFailure(t *testing.T, res cliResult, wantStderr string) {
	t.Helper()
	if res.code != 1 {
		t.Fatalf("exit code = %d, want 1", res.code)
	}
	if res.stdout != "" {
		t.Fatalf("stdout = %q, want empty on failure", res.stdout)
	}
	if !strings.Contains(strings.ToLower(res.stderr), strings.ToLower(wantStderr)) {
		t.Fatalf("stderr = %q, want it to contain %q", res.stderr, wantStderr)
	}
}
