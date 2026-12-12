package cli

import (
	"os"

	"github.com/charmbracelet/huh"
	"golang.org/x/term"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
)

// isTerminalStdin reports whether stdin is an interactive terminal.
func isTerminalStdin() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// interactive reports whether a wizard may run: TTY present and not --no-input.
func interactive(noInput bool) bool {
	return !noInput && isTerminalStdin()
}

// runWizard collects thesis metadata interactively into cfg (Huh forms).
// Only called when interactive() is true.
func runWizard(cfg *config.Thesis) error {
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Student name").Value(&cfg.Student.Name),
			huh.NewInput().Title("Student ID").Value(&cfg.Student.StudentID),
			huh.NewInput().Title("Class").Value(&cfg.Student.Class),
		),
		huh.NewGroup(
			huh.NewInput().Title("Thesis title").Value(&cfg.Thesis.Title),
			huh.NewSelect[string]().
				Title("Primary language").
				Options(
					huh.NewOption("English (en)", "en"),
					huh.NewOption("Tiếng Việt (vi)", "vi"),
				).
				Value(&cfg.Thesis.Language),
			huh.NewInput().Title("Academic year").Value(&cfg.Thesis.AcademicYear),
		),
		huh.NewGroup(
			huh.NewInput().Title("Advisor name").Value(&cfg.Advisor.Name),
		),
	)
	return form.Run()
}
