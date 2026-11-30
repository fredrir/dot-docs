package cli

import (
	"io"
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const (
	helpMaxWidth      = 120
	helpMinColumn     = 10
	helpColumnSpacing = 2
)

// Help styles mirror the theme the CLI used before and leave the layout flat:
// every line starts at column zero so the help text can be copied as-is.
var (
	helpTitleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F5EF34"))
	helpNameStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#7272FF"))
	helpCommandStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF79D0"))
	helpFlagStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#12C78F"))
	helpDimStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#858392"))
	helpCommentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#747282"))
)

type helpRow struct {
	key  string
	help string
}

// writeHelp renders the help for cmd without any leading indentation.
func writeHelp(w io.Writer, cmd *cobra.Command) {
	width := helpWidth(w)
	for _, line := range helpLines(cmd, width) {
		_, _ = lipgloss.Fprintln(w, line)
	}
}

func helpWidth(w io.Writer) int {
	if file, ok := w.(*os.File); ok {
		if width, _, err := term.GetSize(file.Fd()); err == nil && width > 0 {
			return min(width, helpMaxWidth)
		}
	}
	return helpMaxWidth
}

func helpLines(cmd *cobra.Command, width int) []string {
	lines := []string{}

	description := strings.TrimSpace(cmd.Long)
	if description == "" {
		description = strings.TrimSpace(cmd.Short)
	}
	if description != "" {
		lines = append(lines, "")
		lines = append(lines, wrapText(description, width)...)
	}

	lines = append(lines, "")
	lines = append(lines, helpTitle("USAGE"), "", "")
	lines = append(lines, helpUsage(cmd))
	lines = append(lines, "", "")

	if examples := helpExamples(cmd); len(examples) > 0 {
		lines = append(lines, helpTitle("EXAMPLES"), "", "")
		lines = append(lines, examples...)
		lines = append(lines, "", "")
	}

	commands := helpCommandRows(cmd)
	flags := helpFlagRows(cmd)
	column := helpColumn(commands, flags)

	if len(commands) > 0 {
		lines = append(lines, helpTitle("COMMANDS"), "")
		lines = append(lines, renderHelpRows(commands, column)...)
		lines = append(lines, "")
	}
	if len(flags) > 0 {
		lines = append(lines, helpTitle("FLAGS"), "")
		lines = append(lines, renderHelpRows(flags, column)...)
		lines = append(lines, "")
	}

	return lines
}

func helpTitle(title string) string {
	return helpTitleStyle.Render(strings.ToUpper(title))
}

var helpBracketArg = regexp.MustCompile(`\[[^\]]*\]`)

func helpUsage(cmd *cobra.Command) string {
	use := cmd.UseLine()
	hasCommands := cmd.HasAvailableSubCommands() || strings.Contains(use, "[command]")
	hasFlags := cmd.HasAvailableFlags() ||
		strings.Contains(use, "[flags]") || strings.Contains(use, "[--flags]")

	for _, marker := range []string{"[args]", "[flags]", "[--flags]", "[command]"} {
		use = strings.ReplaceAll(use, marker, "")
	}
	args := helpBracketArg.FindAllString(use, -1)
	use = strings.Join(strings.Fields(helpBracketArg.ReplaceAllString(use, "")), " ")

	parts := []string{}
	if fields := strings.Fields(use); len(fields) > 0 {
		parts = append(parts, helpNameStyle.Render(fields[0]))
		if len(fields) > 1 {
			parts = append(parts, helpCommandStyle.Render(" "+strings.Join(fields[1:], " ")))
		}
	}
	if hasCommands {
		parts = append(parts, helpDimStyle.Render(" [command]"))
	}
	for _, arg := range args {
		parts = append(parts, helpDimStyle.Render(" "+arg))
	}
	if hasFlags {
		parts = append(parts, helpDimStyle.Render(" [--flags]"))
	}
	return strings.Join(parts, "")
}

func helpExamples(cmd *cobra.Command) []string {
	if cmd.Example == "" {
		return nil
	}
	raw := strings.Split(cmd.Example, "\n")
	for i, line := range raw {
		raw[i] = strings.TrimSpace(line)
	}
	for len(raw) > 0 && raw[0] == "" {
		raw = raw[1:]
	}
	for len(raw) > 0 && raw[len(raw)-1] == "" {
		raw = raw[:len(raw)-1]
	}

	examples := make([]string, 0, len(raw))
	for _, line := range raw {
		examples = append(examples, helpExampleLine(cmd, line))
	}
	return examples
}

func helpExampleLine(cmd *cobra.Command, line string) string {
	if line == "" {
		return ""
	}
	if strings.HasPrefix(line, "#") {
		return helpCommentStyle.Render(line)
	}

	fields := strings.Fields(line)
	parts := make([]string, 0, len(fields))
	for i, field := range fields {
		switch {
		case i == 0 && field == cmd.Root().Name():
			parts = append(parts, helpNameStyle.Render(field))
		case strings.HasPrefix(field, "-"):
			parts = append(parts, helpFlagToken(field))
		case isRootCommand(cmd, field):
			parts = append(parts, helpCommandStyle.Render(field))
		default:
			parts = append(parts, field)
		}
	}
	return strings.Join(parts, " ")
}

func helpFlagToken(token string) string {
	name, value, ok := strings.Cut(token, "=")
	if !ok {
		return helpFlagStyle.Render(name)
	}
	return helpFlagStyle.Render(name+"=") + value
}

func isRootCommand(cmd *cobra.Command, name string) bool {
	for _, sub := range cmd.Root().Commands() {
		if sub.Name() == name || sub.HasAlias(name) {
			return true
		}
	}
	return false
}

func helpCommandRows(cmd *cobra.Command) []helpRow {
	var rows []helpRow
	for _, sub := range cmd.Commands() {
		if sub.Hidden {
			continue
		}
		rows = append(rows, helpRow{
			key:  helpCommandKey(sub),
			help: capitalizeFirst(sub.Short),
		})
	}
	return rows
}

func helpCommandKey(cmd *cobra.Command) string {
	fields := strings.Fields(cmd.Use)
	if len(fields) == 0 {
		return ""
	}
	var key strings.Builder
	key.WriteString(helpCommandStyle.Render(fields[0]))
	for _, field := range fields[1:] {
		key.WriteString(helpDimStyle.Render(" " + field))
	}
	return key.String()
}

func helpFlagRows(cmd *cobra.Command) []helpRow {
	var rows []helpRow
	cmd.Flags().VisitAll(func(flag *pflag.Flag) {
		if flag.Hidden {
			return
		}
		key := "--" + flag.Name
		if flag.Shorthand != "" {
			key = "-" + flag.Shorthand + " " + key
		}
		help := capitalizeFirst(flag.Usage)
		if showsDefault(flag.DefValue) {
			help += helpDimStyle.Render(" (" + flag.DefValue + ")")
		}
		rows = append(rows, helpRow{key: helpFlagStyle.Render(key), help: help})
	})
	return rows
}

func showsDefault(value string) bool {
	switch value {
	case "", "false", "0", "[]":
		return false
	default:
		return true
	}
}

func helpColumn(groups ...[]helpRow) int {
	column := helpMinColumn
	for _, rows := range groups {
		for _, row := range rows {
			column = max(column, lipgloss.Width(row.key)+helpColumnSpacing)
		}
	}
	return column
}

func renderHelpRows(rows []helpRow, column int) []string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		padding := max(column-lipgloss.Width(row.key), 0)
		lines = append(lines, row.key+strings.Repeat(" ", padding)+row.help)
	}
	return lines
}

// wrapText wraps every source line of text to width using a greedy fill. Blank
// lines and leading indentation are kept so intentionally indented blocks stay
// readable.
func wrapText(text string, width int) []string {
	var lines []string
	for _, source := range strings.Split(text, "\n") {
		trimmed := strings.TrimLeft(source, " \t")
		if strings.TrimSpace(trimmed) == "" {
			lines = append(lines, "")
			continue
		}

		indent := source[:len(source)-len(trimmed)]
		limit := max(width-lipgloss.Width(indent), helpMinColumn)

		line := ""
		for _, word := range strings.Fields(trimmed) {
			switch {
			case line == "":
				line = word
			case lipgloss.Width(line)+1+lipgloss.Width(word) > limit:
				lines = append(lines, indent+line)
				line = word
			default:
				line += " " + word
			}
		}
		lines = append(lines, indent+line)
	}
	return lines
}

func capitalizeFirst(text string) string {
	if text == "" {
		return text
	}
	first, size := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(first)) + text[size:]
}
