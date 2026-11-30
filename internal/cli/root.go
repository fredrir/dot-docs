package cli

import (
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/fredrir/mistral-cli/internal/app"
	"github.com/fredrir/mistral-cli/internal/config"
	"github.com/fredrir/mistral-cli/internal/core"
)

const rootExample = `mistral-cli document.pdf
mistral-cli document.pdf notes.md
mistral-cli --pages 1-4,6-7 document.pdf
mistral-cli --extract header,footer report.pdf
mistral-cli --version
mistral-cli login`

type rootOptions struct {
	inlineMarkdown        bool
	standaloneMarkdown    bool
	standaloneHTML        bool
	confidenceScores      string
	extract               string
	extractBoundedBoxes   bool
	noExtractBoundedBoxes bool
	pages                 string
	model                 string
}

func newRootCommand(svc services) *cobra.Command {
	opts := &rootOptions{}
	cmd := &cobra.Command{
		Use:   "mistral-cli [document] [output]",
		Short: "Convert documents to Markdown with Mistral OCR",
		Long: `Convert local PDFs, Office documents and images to Markdown or HTML with Mistral OCR.

The result is written to the current directory unless an output path is given; existing files are never overwritten. Images are extracted by default, and standalone HTML embeds everything in a single file.`,
		Example:           rootExample,
		Args:              validateRootArgs,
		ValidArgsFunction: completeRootArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			req, err := opts.request(cmd, args)
			if err != nil {
				return err
			}
			return runExtract(cmd, svc.extract, req)
		},
	}
	opts.bind(cmd)
	cmd.AddCommand(newLoginCommand(svc), newLogoutCommand(svc), newCompletionCommand())
	return cmd
}

func validateRootArgs(_ *cobra.Command, args []string) error {
	if len(args) > 2 {
		return fmt.Errorf("too many arguments: expected [document] [output], got %d", len(args))
	}
	return nil
}

func (o *rootOptions) bind(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.BoolVar(&o.inlineMarkdown, "inline-markdown", false, "Write inline Markdown with sibling image files (default format)")
	flags.BoolVar(&o.standaloneMarkdown, "standalone-markdown", false, "Write Markdown with YAML front matter and sibling image files")
	flags.BoolVar(&o.standaloneHTML, "standalone-html", false, "Write one self-contained HTML file with embedded images")
	flags.StringVar(&o.confidenceScores, "confidence-scores", "none", "Write a confidence sidecar with this detail: none, page, block or word")
	flags.StringVar(&o.extract, "extract", "images", "Content to extract: comma-separated images, header, footer (empty for none)")
	flags.BoolVar(&o.extractBoundedBoxes, "extract-bounded-boxes", true, "Request paragraph bounding boxes from the API")
	flags.BoolVar(&o.noExtractBoundedBoxes, "no-extract-bounded-boxes", false, "Do not request paragraph bounding boxes")
	flags.StringVar(&o.pages, "pages", "", "Pages to OCR, one-based, e.g. 1-4,6-7 (default all)")
	flags.StringVar(&o.model, "model", config.DefaultModel, "Mistral OCR model id (any non-empty API model id)")

	_ = cmd.RegisterFlagCompletionFunc("model", completeModel)
	_ = cmd.RegisterFlagCompletionFunc("confidence-scores", completeConfidence)
	_ = cmd.RegisterFlagCompletionFunc("extract", completeExtract)
	_ = cmd.RegisterFlagCompletionFunc("pages", completePages)
}

func (o *rootOptions) request(cmd *cobra.Command, args []string) (app.ExtractRequest, error) {
	format, err := o.format()
	if err != nil {
		return app.ExtractRequest{}, err
	}
	confidence, err := core.ParseConfidence(o.confidenceScores)
	if err != nil {
		return app.ExtractRequest{}, err
	}
	extraction, err := core.ParseExtraction(o.extract)
	if err != nil {
		return app.ExtractRequest{}, err
	}
	pages, err := core.ParsePages(o.pages)
	if err != nil {
		return app.ExtractRequest{}, err
	}
	includeBlocks, err := o.includeBlocks(cmd)
	if err != nil {
		return app.ExtractRequest{}, err
	}
	model := strings.TrimSpace(o.model)
	if model == "" {
		return app.ExtractRequest{}, fmt.Errorf("the --model flag cannot be empty: pass a Mistral OCR model id such as %s", config.DefaultModel)
	}

	req := app.ExtractRequest{
		InputPath:     args[0],
		Model:         model,
		Format:        format,
		Extraction:    extraction,
		Confidence:    confidence,
		Pages:         pages,
		IncludeBlocks: includeBlocks,
	}
	if len(args) > 1 {
		req.OutputPath = args[1]
	}
	return req, nil
}

func (o *rootOptions) format() (core.Format, error) {
	type selectedFormat struct {
		flag   string
		format core.Format
	}
	var selected []selectedFormat
	if o.inlineMarkdown {
		selected = append(selected, selectedFormat{"--inline-markdown", core.FormatInlineMarkdown})
	}
	if o.standaloneMarkdown {
		selected = append(selected, selectedFormat{"--standalone-markdown", core.FormatStandaloneMarkdown})
	}
	if o.standaloneHTML {
		selected = append(selected, selectedFormat{"--standalone-html", core.FormatStandaloneHTML})
	}

	switch len(selected) {
	case 0:
		return core.FormatInlineMarkdown, nil
	case 1:
		return selected[0].format, nil
	default:
		names := make([]string, len(selected))
		for i, choice := range selected {
			names[i] = choice.flag
		}
		return 0, fmt.Errorf("output format flags are mutually exclusive: %s", joinWithAnd(names))
	}
}

func joinWithAnd(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	case 2:
		return items[0] + " and " + items[1]
	default:
		return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
	}
}

func (o *rootOptions) includeBlocks(cmd *cobra.Command) (bool, error) {
	boxesSet := cmd.Flags().Changed("extract-bounded-boxes")
	noBoxesSet := cmd.Flags().Changed("no-extract-bounded-boxes")
	switch {
	case boxesSet && noBoxesSet:
		return false, errors.New("flags --extract-bounded-boxes and --no-extract-bounded-boxes cannot be used together")
	case noBoxesSet:
		return !o.noExtractBoundedBoxes, nil
	case boxesSet:
		return o.extractBoundedBoxes, nil
	default:
		return true, nil
	}
}
