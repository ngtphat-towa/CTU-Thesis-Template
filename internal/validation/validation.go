// Package validation checks a thesis project and returns coded results.
// It never claims to guarantee university acceptance.
package validation

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/environment"
)

// Severity levels.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityInfo    = "info"
)

// Result is one validation finding.
type Result struct {
	RuleID     string
	Severity   string
	File       string
	Message    string
	Suggestion string
}

// Options controls Run.
type Options struct {
	Dir     string
	Strict  bool // warnings fail validation
	Compile bool // attempt a Typst compile when available
}

// HasFailure reports whether results fail validation under strict.
func HasFailure(results []Result, strict bool) bool {
	for _, r := range results {
		if r.Severity == SeverityError {
			return true
		}
		if strict && r.Severity == SeverityWarning {
			return true
		}
	}
	return false
}

// Counts returns (errors, warnings, infos).
func Counts(results []Result) (int, int, int) {
	var e, w, i int
	for _, r := range results {
		switch r.Severity {
		case SeverityError:
			e++
		case SeverityWarning:
			w++
		case SeverityInfo:
			i++
		}
	}
	return e, w, i
}

var requiredPaths = []string{
	"main.typ",
	"thesis.toml",
	"template/config.typ",
	"template/ctu-styles.typ",
	"template/i18n.typ",
	"frontmatter",
	"chapters",
	"backmatter/bibliography.bib",
}

// Run executes all validators against dir.
func Run(opts Options) []Result {
	var results []Result
	results = append(results, validateStructure(opts.Dir)...)
	cfg, cfgResults := validateConfig(opts.Dir)
	results = append(results, cfgResults...)
	results = append(results, validateContent(opts.Dir)...)
	results = append(results, validateReferences(opts.Dir)...)
	results = append(results, validateResources(opts.Dir)...)
	results = append(results, validateFormatting(opts.Dir, cfg)...)
	if opts.Compile {
		results = append(results, validateCompilation(opts.Dir)...)
	}
	return results
}

func validateStructure(dir string) []Result {
	var out []Result
	for _, p := range requiredPaths {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			out = append(out, Result{
				RuleID: "structure.missing", Severity: SeverityError, File: p,
				Message:    "required path is missing",
				Suggestion: "Run 'ctu-thesis init' to restore template files, or see: ctu-thesis guide project-structure",
			})
		}
	}
	// Every #include target must exist (containers chain to leaf files).
	includeRe := regexp.MustCompile(`#include\s+"([^"]+)"`)
	containers := []string{"main.typ"}
	_ = filepath.WalkDir(filepath.Join(dir, "chapters"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".typ") {
			if rel, e := filepath.Rel(dir, p); e == nil {
				containers = append(containers, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	seen := map[string]bool{}
	for _, c := range containers {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(c)))
		if err != nil {
			continue
		}
		for _, m := range includeRe.FindAllStringSubmatch(string(b), -1) {
			target := filepath.Join(filepath.Dir(filepath.Join(dir, filepath.FromSlash(c))), m[1])
			rel, e := filepath.Rel(dir, target)
			rel = filepath.ToSlash(rel)
			if e != nil || seen[rel] {
				continue
			}
			seen[rel] = true
			if _, err := os.Stat(target); err != nil {
				out = append(out, Result{
					RuleID: "structure.include.missing", Severity: SeverityError, File: c,
					Message:    fmt.Sprintf("included file %q is missing", rel),
					Suggestion: "Restore the file or fix the #include; see: ctu-thesis guide project-structure",
				})
			}
		}
	}
	return out
}

func validateConfig(dir string) (*config.Thesis, []Result) {
	path := filepath.Join(dir, "thesis.toml")
	cfg, err := config.Load(path)
	if err != nil {
		return nil, []Result{{
			RuleID: "config.parse", Severity: SeverityError, File: "thesis.toml",
			Message:    err.Error(),
			Suggestion: "Fix thesis.toml syntax, or see: ctu-thesis guide configuration",
		}}
	}
	var out []Result
	for _, i := range cfg.Validate() {
		out = append(out, Result{
			RuleID: i.Code, Severity: i.Severity, File: "thesis.toml",
			Message:    i.Message,
			Suggestion: "Run 'ctu-thesis configure' or see: ctu-thesis guide configuration",
		})
	}
	return cfg, out
}

func validateContent(dir string) []Result {
	p := filepath.Join(dir, "frontmatter", "abstract.typ")
	b, err := os.ReadFile(p)
	if err != nil {
		return nil // structure validator already reported it
	}
	s := string(b)
	if strings.Contains(s, "Write your abstract here") {
		return []Result{{
			RuleID: "content.abstract.placeholder", Severity: SeverityWarning, File: "frontmatter/abstract.typ",
			Message:    "abstract still contains placeholder text",
			Suggestion: "Write a 200-350 word abstract (problem, method, results, conclusions); see: ctu-thesis guide start",
		}}
	}
	words := abstractWordCount(s)
	if words > 0 && (words < 200 || words > 350) {
		return []Result{{
			RuleID: "content.abstract.wordcount", Severity: SeverityWarning, File: "frontmatter/abstract.typ",
			Message:    fmt.Sprintf("abstract is ~%d words; CTU template target is 200-350", words),
			Suggestion: "Trim or expand the abstract to 200-350 words; see: ctu-thesis guide start",
		}}
	}
	return nil
}

// abstractWordCount counts prose words outside Typst comments/imports/headings.
func abstractWordCount(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") {
			continue
		}
		n += len(strings.Fields(t))
	}
	return n
}

var imageRe = regexp.MustCompile(`image\(\s*"([^"]+)"`)

func validateResources(dir string) []Result {
	var out []Result
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".typ") {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if strings.HasPrefix(rel, ".ctu-thesis") || strings.HasPrefix(rel, "output") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for _, m := range imageRe.FindAllStringSubmatch(string(b), -1) {
			img := m[1]
			if strings.Contains(img, "://") {
				continue
			}
			target := filepath.Join(filepath.Dir(p), img)
			if _, err := os.Stat(target); err != nil {
				out = append(out, Result{
					RuleID: "resources.image.missing", Severity: SeverityError, File: filepath.ToSlash(rel),
					Message:    fmt.Sprintf("image %q not found", img),
					Suggestion: "Fix the image path or add the file; see: ctu-thesis guide figures",
				})
			}
		}
		return nil
	})
	return out
}

func validateFormatting(dir string, cfg *config.Thesis) []Result {
	if cfg == nil {
		return nil
	}
	var out []Result
	// The config validator already checks enum validity; here we check the
	// template actually provides the selected preset.
	ct, err := os.ReadFile(filepath.Join(dir, "template", "config.typ"))
	if err == nil {
		if !strings.Contains(string(ct), cfg.Format.Ruleset) {
			out = append(out, Result{
				RuleID: "formatting.ruleset.unknown", Severity: SeverityError, File: "template/config.typ",
				Message:    fmt.Sprintf("template does not define ruleset %q", cfg.Format.Ruleset),
				Suggestion: "Re-run 'ctu-thesis init' with a current template, or pick ctu-primary/ctu-legacy; see: ctu-thesis guide formatting",
			})
		}
	}
	return out
}

func validateCompilation(dir string) []Result {
	deps := environment.DefaultDeps()
	typst := deps.FindTypst()
	if typst == "" {
		return []Result{{
			RuleID: "compilation.skipped", Severity: SeverityInfo, File: "main.typ",
			Message:    "Typst not found — compilation not checked (NOT RUN)",
			Suggestion: "Run 'ctu-thesis setup' or see: ctu-thesis guide compilation-errors",
		}}
	}
	tmp, err := os.CreateTemp("", "ctu-check-*.pdf")
	if err != nil {
		return nil
	}
	outPath := tmp.Name()
	tmp.Close()
	defer os.Remove(outPath)
	cmd := exec.Command(typst, "compile", "main.typ", outPath)
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(b))
		if len(msg) > 600 {
			msg = msg[:600] + "…"
		}
		return []Result{{
			RuleID: "compilation.failed", Severity: SeverityError, File: "main.typ",
			Message:    "document does not compile: " + msg,
			Suggestion: "Fix the Typst errors above; see: ctu-thesis guide compilation-errors",
		}}
	}
	return nil
}
