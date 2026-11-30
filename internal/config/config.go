// Package config holds the process-wide constants shared by the CLI and its
// adapters. Nothing here performs IO; adapters read the environment themselves.
package config

// Version is the CLI version. Release builds override it with
// -ldflags "-X github.com/fredrir/mistral-cli/internal/config.Version=<version>".
var Version = "dev"

const (
	// Name is the executable and keyring service name.
	Name = "mistral-cli"
	// Description is shown in help output and OS integration points.
	Description = "Convert PDFs and other documents to Markdown with Mistral OCR."

	// APIKeyEnv holds an API key supplied by the environment. When set it takes
	// precedence over the OS keychain.
	APIKeyEnv = "MISTRAL_API_KEY"
	// BaseURLEnv overrides the Mistral API base URL (useful for tests/proxies).
	BaseURLEnv = "MISTRAL_API_BASE_URL"
	// DefaultBaseURL is the public Mistral API.
	DefaultBaseURL = "https://api.mistral.ai"

	// DefaultModel is the Mistral OCR alias that always points at the newest
	// usable OCR model (currently mistral-ocr-4-1).
	DefaultModel = "mistral-ocr-latest"
	// KeyringService and KeyringUser address the stored API key in the OS
	// credential store.
	KeyringService = Name
	KeyringUser    = "api-key"
)

// KnownOCRModels are offered by shell completion. The API accepts any model id,
// so this list is a convenience, not a validation whitelist.
var KnownOCRModels = []string{
	"mistral-ocr-latest",
	"mistral-ocr-4-1",
	"mistral-ocr-4-0",
	"mistral-ocr-2512",
}
