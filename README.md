# mistral-cli

Convert local PDFs, Office documents and images to Markdown or self-contained HTML with Mistral OCR.

## Install

```sh
go install github.com/fredrir/mistral-cli@latest
```
or build locally:
```sh
go build -o mistral-cli .
# or
go install .
```

Single Go binary; no runtime dependencies beyond a keyring service for the stored key.

## Quick start

```sh
mistral-cli login                # paste key, stored in the OS keychain
mistral-cli extract document.pdf # -> document.md
```

Document extraction runs as the `extract` subcommand; a bare file argument is
rejected with a hint to use it.

## Commands

| Command | Value |
| --- | --- |
| `mistral-cli` | Print help (no arguments) |
| `mistral-cli help [command]` | Help for a command |
| `mistral-cli login` | Verify the key (`GET /v1/models`), then store it |
| `mistral-cli logout` | Remove the stored key (succeeds when absent) |
| `mistral-cli extract <document> [output]` | OCR one file |
| `mistral-cli completion [bash\|zsh\|fish\|powershell]` | Print a completion script |
| `mistral-cli --version`, `-v` | Version (flag, not a subcommand) |

## Flags

Flags for the `extract` command. Format flags are mutually exclusive; inline Markdown is used when none is set.

| Flag | Default | Value |
| --- | --- | --- |
| `--inline-markdown` | default | `.md`, pages concatenated, images as sibling files |
| `--standalone-markdown` | off | `.md` with YAML front matter: `title`, `source`, `model`, `pages`, `generated_at` |
| `--standalone-html` | off | One self-contained `.html`: embedded CSS, images as data URIs |
| `--confidence-scores` | `none` | `none`, `page`, `block`, `word`; writes a sidecar |
| `--extract` | `images` | Comma list of `images`, `header`, `footer`; empty or `none` extracts nothing |
| `--extract-bounded-boxes` | `true` | Request paragraph bounding boxes |
| `--no-extract-bounded-boxes` | `false` | Do not request boxes; cannot be combined with the explicit positive flag |
| `--pages` | all | One-based selection, `1-4,6-7` (converted to 0-based for the API) |
| `--model` | `mistral-ocr-latest` | Any non-empty OCR model id |
| `--help`, `-h` | — | Help |
| `--version`, `-v` | — | Version (`mistral-cli version dev` for source builds) |

## Environment

| Env | Default | Value |
| --- | --- | --- |
| `MISTRAL_API_KEY` | unset | API key; overrides the keyring |
| `MISTRAL_API_BASE_URL` | `https://api.mistral.ai` | API base URL |

## Output

| Case | Result |
| --- | --- |
| No output argument | Input basename in the current directory with `.md`/`.html` |
| Derived name taken | `name (1).md`, `name (2).md`, … |
| Explicit output | Exact path; an existing file or directory is an error, nothing is overwritten |
| Missing output parent | Created |
| Images (Markdown modes, `--extract images`) | `<output-stem>_images/` next to the output, links rewritten; taken name gets ` (1)` |
| HTML mode | No asset files; images embedded |
| `--confidence-scores page\|block\|word` | `<output-stem>.confidence.json` (`model`, `granularity`, `pages`) |
| stdout | One `✓ <path>` per artifact: output first, sidecar second |
| stderr | Progress spinner (TTY only) and errors |
| Exit code | `0` success or help, `1` error |

## Authentication

| Store | Value |
| --- | --- |
| Keyring | macOS Keychain, Linux Secret Service, Windows Credential Manager |
| Entry | Service `mistral-cli`, user `api-key` |
| Fallback | None; no plaintext storage. Unavailable keyring tells you to set `MISTRAL_API_KEY` |
| `login` | Verifies before replacing; a rejected key leaves the old one |
| `logout` | Idempotent; `MISTRAL_API_KEY` is not affected |
| Non-TTY `login` | Reads the first line of stdin |

## Supported inputs

| Kind | Extensions |
| --- | --- |
| Document | `pdf`, `docx`, `doc`, `pptx`, `ppt`, `xlsx`, `xls`, `csv`, `txt`, `rtf`, `epub` |
| Image | `png`, `jpg`, `jpeg`, `webp` |

Limits: 50 MB per file, 1000 pages per request. Files are sent inline as base64 data URLs.

## Examples

```sh
mistral-cli extract document.pdf
mistral-cli extract document.pdf notes.md
mistral-cli extract --pages 1-4,6-7 document.pdf
mistral-cli extract --extract header,footer report.pdf
mistral-cli extract --standalone-html slides.pptx slides.html
mistral-cli extract --confidence-scores word scan.pdf
mistral-cli --version
```

## Shell completion

```sh
source <(mistral-cli completion zsh)                    # current session
mistral-cli completion zsh > "${fpath[1]}/_mistral-cli" # permanent, then start a new shell
```

`bash`, `fish` and `powershell` are supported by the same command.

## Development

```sh
go build ./...
go test ./...
go vet ./...
golangci-lint run
```

API reference: `docs/Mistral_Document_Ai_Docs.md`.