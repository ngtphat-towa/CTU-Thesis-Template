package validation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/config"
	"github.com/phatngth-dev/CTU-Thesis-Template/internal/project"
)

func scaffold(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "proj")
	if _, err := project.Create(project.CreateOptions{Dir: dir, Config: config.Defaults("en")}); err != nil {
		t.Fatal(err)
	}
	return dir
}

func byRule(results []Result, id string) []Result {
	var out []Result
	for _, r := range results {
		if r.RuleID == id {
			out = append(out, r)
		}
	}
	return out
}

func TestFreshProjectHasPlaceholderWarningOnly(t *testing.T) {
	dir := scaffold(t)
	results := Run(Options{Dir: dir})
	if HasFailure(results, false) {
		t.Errorf("fresh project must not fail non-strict:\n%+v", results)
	}
	if len(byRule(results, "content.abstract.placeholder")) != 1 {
		t.Errorf("expected abstract placeholder warning:\n%+v", results)
	}
	if !HasFailure(results, true) {
		t.Error("strict mode must fail on warnings")
	}
	if len(byRule(results, "references.citation.missing")) != 0 {
		t.Errorf("fresh project citations must resolve:\n%+v", results)
	}
	if len(byRule(results, "resources.image.missing")) != 0 {
		t.Errorf("logo must resolve:\n%+v", byRule(results, "resources.image.missing"))
	}
}

func TestMissingFileAndBrokenCitation(t *testing.T) {
	dir := scaffold(t)
	if err := os.Remove(filepath.Join(dir, "chapters/part1/01-context.typ")); err != nil {
		t.Fatal(err)
	}
	chap := filepath.Join(dir, "chapters/part3/01-conclusion.typ")
	b, _ := os.ReadFile(chap)
	_ = os.WriteFile(chap, append(b, []byte("\nSee @missing2026 for details.\n")...), 0o644)

	results := Run(Options{Dir: dir})
	if len(byRule(results, "structure.include.missing")) == 0 {
		t.Errorf("expected structure.include.missing:\n%+v", results)
	}
	miss := byRule(results, "references.citation.missing")
	if len(miss) != 1 || miss[0].Severity != SeverityError {
		t.Errorf("expected one citation error:\n%+v", results)
	}
	if !HasFailure(results, false) {
		t.Error("errors must fail validation")
	}
}

func TestBrokenConfig(t *testing.T) {
	dir := scaffold(t)
	p := filepath.Join(dir, "thesis.toml")
	cfg, _ := config.Load(p)
	cfg.Thesis.Language = "fr"
	cfg.Format.CitationStyle = "chicago"
	if err := config.Save(p, cfg); err != nil {
		t.Fatal(err)
	}
	results := Run(Options{Dir: dir})
	if len(byRule(results, "config.thesis.language.invalid")) == 0 {
		t.Errorf("expected language error:\n%+v", results)
	}
	if len(byRule(results, "config.format.citation_style.invalid")) == 0 {
		t.Errorf("expected citation_style error:\n%+v", results)
	}
}
