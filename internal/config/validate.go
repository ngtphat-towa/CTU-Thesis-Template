package config

import "strings"

// Severity levels for config issues (validation package promotes these).
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
)

// Issue is one coded configuration problem.
type Issue struct {
	Code     string // e.g. "config.thesis.title.required"
	Severity string // SeverityError | SeverityWarning
	Field    string // TOML path, e.g. "thesis.title"
	Message  string
}

func (i Issue) hasErrors() bool { return i.Severity == SeverityError }

// HasErrors reports whether any issue is an error.
func HasErrors(issues []Issue) bool {
	for _, i := range issues {
		if i.hasErrors() {
			return true
		}
	}
	return false
}

// Validate checks schema and required fields. Localized-field gaps in the
// non-primary locale are not issues here (Typst synthesis falls back);
// gaps in the primary locale are warnings.
func (t *Thesis) Validate() []Issue {
	var issues []Issue
	add := func(code, sev, field, msg string) {
		issues = append(issues, Issue{Code: code, Severity: sev, Field: field, Message: msg})
	}
	if t.SchemaVersion != 1 {
		add("config.schema.unsupported", SeverityError, "schema_version",
			"unsupported schema_version; expected 1")
	}
	if strings.TrimSpace(t.Thesis.Title) == "" {
		add("config.thesis.title.required", SeverityError, "thesis.title", "thesis title is required")
	}
	if t.Thesis.Language != "en" && t.Thesis.Language != "vi" {
		add("config.thesis.language.invalid", SeverityError, "thesis.language", `language must be "en" or "vi"`)
	}
	if strings.TrimSpace(t.Student.Name) == "" {
		add("config.student.name.required", SeverityError, "student.name", "student name is required")
	}
	if strings.TrimSpace(t.Student.StudentID) == "" {
		add("config.student.id.required", SeverityError, "student.student_id", "student ID is required")
	}
	if strings.TrimSpace(t.Advisor.Name) == "" {
		add("config.advisor.name.empty", SeverityWarning, "advisor.name", "advisor name is empty")
	}
	if t.Format.Ruleset != "" && t.Format.Ruleset != "ctu-primary" && t.Format.Ruleset != "ctu-legacy" {
		add("config.format.ruleset.invalid", SeverityError, "format.ruleset", "unknown ruleset preset")
	}
	if t.Format.CitationStyle != "" && t.Format.CitationStyle != "ieee" && t.Format.CitationStyle != "apa" {
		add("config.format.citation_style.invalid", SeverityError, "format.citation_style", `citation_style must be "ieee" or "apa"`)
	}
	if t.Format.FontSizePt != 0 && (t.Format.FontSizePt < 9 || t.Format.FontSizePt > 16) {
		add("config.format.font_size.invalid", SeverityError, "format.font_size_pt", "font_size_pt must be between 9 and 16 (0 = template default 13)")
	}
	if t.Format.LeadingCm != 0 && (t.Format.LeadingCm < 0 || t.Format.LeadingCm > 0.6) {
		add("config.format.leading_cm.invalid", SeverityError, "format.leading_cm", "leading_cm must be between 0 and 0.6 (0 = template default 0.25)")
	}

	lang := t.Thesis.Language
	if lang != "en" && lang != "vi" {
		lang = "en"
	}
	loc := t.LocaleFor(lang)
	prefix := "locales." + lang
	if strings.TrimSpace(loc.Degree) == "" {
		add("config.locale.degree.missing", SeverityWarning, prefix+".degree", "primary locale degree is empty")
	}
	if strings.TrimSpace(loc.Major) == "" {
		add("config.locale.major.missing", SeverityWarning, prefix+".major", "primary locale major is empty")
	}
	if len([]rune(loc.ShortTitle)) > 50 {
		add("config.locale.short_title.long", SeverityWarning, prefix+".short_title", "short_title exceeds 50 characters")
	}
	if n := len(loc.Keywords); n > 0 && (n < 3 || n > 5) {
		add("config.locale.keywords.count", SeverityWarning, prefix+".keywords", "expected 3-5 keywords in primary locale")
	}
	return issues
}
