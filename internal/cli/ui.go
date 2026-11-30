package cli

import (
	"io"
	"os"
	"sync"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func successMark() string {
	return lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Bold(true).Render("✓")
}

func printSuccess(w io.Writer, text string) error {
	_, err := lipgloss.Fprintln(w, successMark()+" "+text)
	return err
}

func isTerminal(v any) bool {
	file, ok := v.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

type spinnerModel struct {
	spinner spinner.Model
	label   string
}

func newSpinnerModel(label string) spinnerModel {
	sp := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("6"))),
	)
	return spinnerModel{spinner: sp, label: label}
}

func (m spinnerModel) Init() tea.Cmd { return m.spinner.Tick }

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m spinnerModel) View() tea.View {
	label := lipgloss.NewStyle().Faint(true).Render(m.label)
	return tea.NewView(m.spinner.View() + " " + label)
}

// startSpinner shows progress on w and returns an idempotent stop function.
// Nothing is drawn when w is not a terminal, so piped stdout/stderr stay clean.
func startSpinner(w io.Writer, label string) func() {
	if !isTerminal(w) {
		return func() {}
	}
	program := tea.NewProgram(
		newSpinnerModel(label),
		tea.WithOutput(w),
		tea.WithInput(nil),
		tea.WithoutSignalHandler(),
	)
	go func() { _, _ = program.Run() }()

	var once sync.Once
	return func() {
		once.Do(func() {
			program.Send(tea.Quit())
			program.Wait()
		})
	}
}
