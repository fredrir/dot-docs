package config

var Version = "dev"

const (
	Name = "dot-docs"
	Description = "Convert PDFs and other documents to Markdown with Mistral OCR."

	APIKeyEnv = "MISTRAL_API_KEY"
	BaseURLEnv = "MISTRAL_API_BASE_URL"
	DefaultBaseURL = "https://api.mistral.ai"

	DefaultModel = "mistral-ocr-latest"
	KeyringService = Name
	KeyringUser    = "api-key"
)

var KnownOCRModels = []string{
	"mistral-ocr-latest",
	"mistral-ocr-4-1",
	"mistral-ocr-4-0",
	"mistral-ocr-2512",
}
