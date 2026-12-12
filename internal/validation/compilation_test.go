package validation

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func fakeTypstScript(t *testing.T, fail bool) string {
	t.Helper()
	dir := t.TempDir()
	code := "0"
	if fail {
		code = "1"
	}
	if runtime.GOOS == "windows" {
		script := "@echo off\r\n" +
			"if \"%~1\"==\"--version\" (echo typst 0.12.0 (fake) & exit /b 0)\r\n" +
			"set \"last=\"\r\n" +
			":loop\r\n" +
			"if \"%~1\"==\"\" goto done\r\n" +
			"set \"last=%~1\"\r\n" +
			"shift\r\n" +
			"goto loop\r\n" +
			":done\r\n" +
			"echo x>\"%last%\"\r\n" +
			"exit /b " + code + "\r\n"
		if err := os.WriteFile(filepath.Join(dir, "typst.cmd"), []byte(script), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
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
