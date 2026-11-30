# dot-docs

Convert local PDFs, Office documents and images to Markdown or self-contained HTML with Mistral OCR.

## Install

### Install trough Github Releases

Download the [Github Release](https://github.com/fredrir/dot-docs/releases). Then add the executable [to your shell's PATH](https://gist.github.com/andatoshiki/d3d02353ee57d87378af60b84569de85) to run dot-docs from any cwd

### Install with Go

You can also install it with Go:

```sh
go install github.com/fredrir/dot-docs@latest
```

### Install Locally

Or you can build and install the CLI locally:

```sh
git clone https://github.com/fredrir/dot-docs
cd dot-docs

go build -o dot-docs .
# or
go install .
```

## Quick start

```sh
dot-docs login # add Mistral API Key
dot-docs extract document.pdf # -> document.md
```

## Examples

```sh
dot-docs extract document.pdf                                   # -> document.md
dot-docs extract document.pdf notes.md                          # -> notes.md
dot-docs extract --pages 1-4,6-7 document.pdf                   # -> document.md, page 1, 2, 3, 4, 6 and 7
dot-docs extract --extract header,footer report.pdf             # -> document.md
dot-docs extract --standalone-html slides.pptx slides.html      # -> slides.html
dot-docs extract --confidence-scores word scan.pdf              # -> scan.md and scan.confidence.json
dot-docs --version
```

## Commands

| Command | Value |
| --- | --- |
| `dot-docs` | Print help (no arguments) |
| `dot-docs help [command]` | Help for a command |
| `dot-docs login` | Verify the key (`GET /v1/models`), then store it |
| `dot-docs logout` | Remove the stored key (succeeds when absent) |
| `dot-docs extract <document> [output]` | OCR one file |
| `dot-docs completion [bash\|zsh\|fish\|powershell]` | Print a completion script |
| `dot-docs --version`, `-v` | Version (flag, not a subcommand) |

## Flags

Flags for the `extract` command:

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
| `--version`, `-v` | — | Version (`dot-docs version dev` for source builds) |

## Supported inputs

| Kind | Extensions |
| --- | --- |
| Document | `pdf`, `docx`, `doc`, `pptx`, `ppt`, `xlsx`, `xls`, `csv`, `txt`, `rtf`, `epub` |
| Image | `png`, `jpg`, `jpeg`, `webp` |

> **Limits:** 50 MB per file, 1000 pages per request

## Shell completion

Shell completions for `bash`, `fish`, `powershell` and `zsh` are supported, and can be added trough `dot-docs completion [bash | fish | powershell | zsh]`. Example with zsh:

```sh
source <(dot-docs completion zsh)                 # current session
dot-docs completion zsh > "${fpath[1]}/_dot-docs" # permanent, then start a new shell
```