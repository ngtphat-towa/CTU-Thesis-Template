package validation

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func fakeTypstScript(t *testing.T, fail bool) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake typst script is POSIX-only")
	}
	dir := t.TempDir()
	code := "0"
	if fail {
		code = "1"
	}
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo 'typst 0.12.0 (fake)'; exit 0; fi\n" +
		"last=''; for a in \"$@\"; do last=\"$a\"; done\n" +
		"printf '%%PDF-fake' > \"$last\" 2>/dev/null || true\n" +
		"exit " + code + "\n"
	if err := os.WriteFile(filepath.Join(dir, "typst"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestCompilationValidatorWithFakeTypst(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake typst only")
	}
	dir := scaffold(t)

	// Success path: no compilation results.
	okDir := fakeTypstScript(t, false)
	t.Setenv("PATH", okDir)
	t.Setenv("HOME", t.TempDir())
	results := Run(Options{Dir: dir, Compile: true})
	if len(byRule(results, "compilation.failed")) != 0 {
		t.Errorf("fake success compile must not fail:\n%+v", results)
	}
	if len(byRule(results, "compilation.skipped")) != 0 {
		t.Errorf("typst was faked on PATH, must not skip:\n%+v", results)
	}

	// Failure path: compilation.failed error.
	badDir := fakeTypstScript(t, true)
	t.Setenv("PATH", badDir)
	results = Run(Options{Dir: dir, Compile: true})
	if len(byRule(results, "compilation.failed")) != 1 {
		t.Errorf("expected compilation.failed:\n%+v", results)
	}
}
