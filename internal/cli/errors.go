package cli

import (
	"fmt"
	"io"
	"strings"

	"charm.land/lipgloss/v2"
)

var errorHeaderStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(lipgloss.Color("#FFFAF1")).
	Background(lipgloss.Color("#FF388B")).
	Padding(0, 1)

func writeError(w io.Writer, err error) {
	if !isTerminal(w) {
		_, _ = fmt.Fprintln(w, err.Error())
		return
	}
	_, _ = lipgloss.Fprintln(w, errorHeaderStyle.Render("ERROR"))
	_, _ = lipgloss.Fprintln(w, err.Error()+".")
	_, _ = lipgloss.Fprintln(w)
	if isUsageError(err) {
		_, _ = lipgloss.Fprintln(w, "Try "+helpFlagStyle.Render("--help")+" for usage.")
		_, _ = lipgloss.Fprintln(w)
	}
}

func isUsageError(err error) bool {
	for _, prefix := range []string{
		"flag needs an argument:",
		"unknown flag:",
		"unknown shorthand flag:",
		"unknown command",
		"invalid argument",
	} {
		if strings.HasPrefix(err.Error(), prefix) {
			return true
		}
	}
	return false
}
