package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/config"
)

// configFlags are the thesis metadata flags shared by new/init/configure.
type configFlags struct {
	title         string
	language      string
	academicYear  string
	studentName   string
	studentID     string
	class         string
	advisorName   string
	citationStyle string
	ruleset       string
	fontSize      float64
	leading       float64
}

var configFlagNames = []string{
	"title", "language", "academic-year", "student-name", "student-id",
	"class", "advisor-name", "citation-style", "ruleset", "font-size", "leading-cm",
}

func (f *configFlags) register(cmd *cobra.Command) {
	fl := cmd.Flags()
	fl.StringVar(&f.title, "title", "", "thesis title")
	fl.StringVar(&f.language, "language", "", "primary language: en or vi")
	fl.StringVar(&f.academicYear, "academic-year", "", "academic year, e.g. 2026-2027")
	fl.StringVar(&f.studentName, "student-name", "", "student full name")
	fl.StringVar(&f.studentID, "student-id", "", "student ID, e.g. B2026001")
	fl.StringVar(&f.class, "class", "", "student class")
	fl.StringVar(&f.advisorName, "advisor-name", "", "advisor name")
	fl.StringVar(&f.citationStyle, "citation-style", "", "citation style: ieee or apa")
	fl.StringVar(&f.ruleset, "ruleset", "", "formatting ruleset preset: ctu-primary or ctu-legacy")
	fl.Float64Var(&f.fontSize, "font-size", 0, "body font size in pt (9-16, default 13)")
	fl.Float64Var(&f.leading, "leading-cm", 0, "extra line spacing in cm (0-0.6, default 0.25)")
}

// anyChanged reports whether the user set at least one config flag.
func (f *configFlags) anyChanged(cmd *cobra.Command) bool {
	for _, n := range configFlagNames {
		if cmd.Flags().Changed(n) {
			return true
		}
	}
	return false
}

// applyTo writes non-empty flag values into cfg.
func (f *configFlags) applyTo(cfg *config.Thesis) {
	if f.title != "" {
		cfg.Thesis.Title = f.title
	}
	if f.language != "" {
		cfg.Thesis.Language = f.language
	}
	if f.academicYear != "" {
		cfg.Thesis.AcademicYear = f.academicYear
	}
	if f.studentName != "" {
		cfg.Student.Name = f.studentName
	}
	if f.studentID != "" {
		cfg.Student.StudentID = f.studentID
	}
	if f.class != "" {
		cfg.Student.Class = f.class
	}
	if f.advisorName != "" {
		cfg.Advisor.Name = f.advisorName
	}
	if f.citationStyle != "" {
		cfg.Format.CitationStyle = f.citationStyle
	}
	if f.ruleset != "" {
		cfg.Format.Ruleset = f.ruleset
	}
	if f.fontSize != 0 {
		cfg.Format.FontSizePt = f.fontSize
	}
	if f.leading != 0 {
		cfg.Format.LeadingCm = f.leading
	}
}

// defaultsWithFlags builds a fresh config from flags (language picks defaults).
func (f *configFlags) defaultsWithFlags() *config.Thesis {
	cfg := config.Defaults(firstNonEmpty(f.language, "en"))
	f.applyTo(cfg)
	return cfg
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// formatIssues renders config issues as CLI diagnostics.
func formatIssues(issues []config.Issue) string {
	var b strings.Builder
	for _, i := range issues {
		b.WriteString("- " + i.Code + ": " + i.Message + "\n")
	}
	return b.String()
}
