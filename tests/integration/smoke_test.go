// Package integration exercises the golden workflow:
// create (en+vi) -> validate -> build, in temporary directories.
package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/document"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/project"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/validation"
)

func TestGoldenWorkflow(t *testing.T) {
	typst, lookErr := exec.LookPath("typst")
	for _, lang := range []string{"en", "vi"} {
		dir := filepath.Join(t.TempDir(), "thesis")
		cfg := config.Defaults(lang)
		cfg.Student.Name = "Nguyễn Văn Ăn"
		cfg.Thesis.Title = "Golden Workflow Thesis"
		if _, err := project.Create(project.CreateOptions{Dir: dir, Config: cfg}); err != nil {
			t.Fatalf("%s create: %v", lang, err)
		}
		results := validation.Run(validation.Options{Dir: dir, Compile: false})
		if validation.HasFailure(results, false) {
			t.Errorf("%s validation failed on fresh project: %+v", lang, results)
		}
		if lookErr != nil {
			t.Logf("%s: typst not found — build step NOT RUN", lang)
			continue
		}
		pdf, err := document.Build(document.BuildOptions{Dir: dir, TypstPath: typst})
		if err != nil {
			t.Fatalf("%s build: %v", lang, err)
		}
		fi, err := os.Stat(pdf)
		if err != nil || fi.Size() == 0 {
			t.Errorf("%s pdf missing/empty: err=%v", lang, err)
		}
	}
}
