// Package document manages Typst compilation so students never see raw
// compiler commands. It validates config first and writes only under the
// project's output directory.
package document

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/environment"
)

// BuildOptions controls Build.
type BuildOptions struct {
	Dir       string
	Output    string // empty → <Dir>/output/thesis.pdf; relative → under Dir
	TypstPath string // empty → auto-detect
}

func runtimeGOOS() string { return runtime.GOOS }

// ResolveOutput returns the absolute output PDF path for opts.
func ResolveOutput(opts BuildOptions) string {
	out := opts.Output
	if out == "" {
		out = filepath.Join("output", "thesis.pdf")
	}
	if !isAbsPath(out) {
		out = filepath.Join(opts.Dir, out)
	}
	return out
}

// isAbsPath reports whether p is absolute for the host OS. Windows rooted
// paths ("\proj\x.pdf") are not filepath.IsAbs (no volume), so treat a
// leading separator or a volume name as absolute too.
func isAbsPath(p string) bool {
	if filepath.IsAbs(p) || filepath.VolumeName(p) != "" {
		return true
	}
	return strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\")
}

// Build compiles the thesis in opts.Dir and returns the PDF path.
func Build(opts BuildOptions) (string, error) {
	cfgPath := filepath.Join(opts.Dir, "thesis.toml")
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return "", err
	}
	if issues := cfg.Validate(); config.HasErrors(issues) {
		var msgs []string
		for _, i := range issues {
			if i.Severity == config.SeverityError {
				msgs = append(msgs, i.Code+": "+i.Message)
			}
		}
		return "", fmt.Errorf("invalid configuration: %s", strings.Join(msgs, "; "))
	}
	typst := opts.TypstPath
	if typst == "" {
		typst = environment.DefaultDeps().FindTypst()
	}
	if typst == "" {
		return "", fmt.Errorf("Typst not found. Run 'ctu-thesis setup' or: %s", environment.ManualInstructions(runtimeGOOS()))
	}
	if _, err := os.Stat(filepath.Join(opts.Dir, "main.typ")); err != nil {
		return "", fmt.Errorf("main.typ not found in %s (run 'ctu-thesis init' first)", opts.Dir)
	}
	out := ResolveOutput(opts)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	cmd := exec.Command(typst, "compile", "main.typ", out)
	cmd.Dir = opts.Dir
	if b, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(b))
		if len(msg) > 1200 {
			msg = msg[:1200] + "…"
		}
		return "", fmt.Errorf("Typst compilation failed:\n%s", msg)
	}
	return out, nil
}
