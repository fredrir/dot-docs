# Contributing to dot-docs

Thank you for contributing code, tests, documentation, bug reports, or design feedback. Open focused pull requests where possible and describe how the change was tested.

## Development

### Environment

| Env | Default | Value |
| --- | --- | --- |
| `MISTRAL_API_KEY` | unset | API key; overrides the keyring |
| `MISTRAL_API_BASE_URL` | `https://api.mistral.ai` | API base URL |

### Authentication

| Store | Value |
| --- | --- |
| Keyring | macOS Keychain, Linux Secret Service, Windows Credential Manager |
| Entry | Service `dot-docs`, user `api-key` |
| Fallback | None; no plaintext storage. Unavailable keyring tells you to set `MISTRAL_API_KEY` |
| `login` | Verifies before replacing; a rejected key leaves the old one |
| `logout` | Idempotent; `MISTRAL_API_KEY` is not affected |
| Non-TTY `login` | Reads the first line of stdin |

### Output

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

### Useful Commands

```sh
go build ./...
go test ./...
go vet ./...
golangci-lint run
```

### Publishing a release

Tag the commit you want to release with a version and push the tag:

```sh
git tag -a v1.0.0 -m "Relase v1.0.0"
git push origin v1.0.0
```

The packaged CLI reports the tag with `dot-docs --version`.

### API reference

API reference can be found in [docs/Mistral_Document_Ai_Docs.md](docs/Mistral_Document_Ai_Docs.md)