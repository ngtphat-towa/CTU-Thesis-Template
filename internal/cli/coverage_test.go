package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// writeFakeTypst creates a minimal fake `typst` executable in a temp dir
// (POSIX only) and returns that dir.
func writeFakeTypst(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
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
			"exit /b 0\r\n"
		if err := os.WriteFile(filepath.Join(dir, "typst.cmd"), []byte(script), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo 'typst 0.12.0 (fake)'; exit 0; fi\n" +
		"last=''; for a in \"$@\"; do last=\"$a\"; done\n" +
		"printf '%%PDF-fake' > \"$last\"\n"
	if err := os.WriteFile(filepath.Join(dir, "typst"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestTemplateStatusCommand(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proj")
	if _, _, err := runRoot(t, "new", dir, "--no-input"); err != nil {
		t.Fatal(err)
	}
	out, _, err := runRoot(t, "template", "status", "--dir", dir)
	if err != nil {
		t.Fatalf("template status: %v", err)
	}
	if !strings.Contains(out, "up to date") {
		t.Errorf("expected up-to-date:\n%s", out)
	}
	// Older marker -> update available, files untouched.
	marker := filepath.Join(dir, ".ctu-thesis", "template-version")
	if err := os.WriteFile(marker, []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, _, err = runRoot(t, "template", "status", "--dir", dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "update is available") {
		t.Errorf("expected update available:\n%s", out)
	}
	// Bare `template` behaves like status.
	out, _, err = runRoot(t, "template", "--dir", dir)
	if err != nil || !strings.Contains(out, "update is available") {
		t.Errorf("bare template cmd: err=%v out=%s", err, out)
	}
	// Upgrade refuses and modifies nothing.
	_, _, err = runRoot(t, "template", "upgrade", "--dir", dir)
	if ExitCode(err) != 1 {
		t.Errorf("upgrade must exit 1, got %v", err)
	}
	b, _ := os.ReadFile(marker)
	if string(b) != "1.0.0\n" {
		t.Errorf("upgrade modified marker: %q", b)
	}
}

func TestGuideCommand(t *testing.T) {
	out, _, err := runRoot(t, "guide")
	if err != nil || !strings.Contains(out, "guide start") {
		t.Errorf("guide list: err=%v out=%s", err, out)
	}
	out, _, err = runRoot(t, "guide", "citations", "--lang", "vi")
	if err != nil || !strings.Contains(out, "Trích dẫn") {
		t.Errorf("guide vi: err=%v out=%s", err, out)
	}
	out, _, err = runRoot(t, "guide", "citations")
	if err != nil || !strings.Contains(out, "citation") {
		t.Errorf("guide en: err=%v out=%s", err, out)
	}
	_, _, err = runRoot(t, "guide", "no-such-topic")
	if ExitCode(err) != 2 {
		t.Errorf("unknown topic must exit 2, got %v", err)
	}
}

func TestBuildCommandWithFakeTypst(t *testing.T) {
	fakeDir := writeFakeTypst(t)
	t.Setenv("PATH", fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	dir := filepath.Join(t.TempDir(), "proj")
	if _, _, err := runRoot(t, "new", dir, "--no-input"); err != nil {
		t.Fatal(err)
	}
	out, _, err := runRoot(t, "build", "--dir", dir)
	if err != nil {
		t.Fatalf("build: %v (%s)", err, out)
	}
	if !strings.Contains(out, "PDF generated") {
		t.Errorf("expected PDF generated:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "output", "thesis.pdf")); err != nil {
		t.Errorf("pdf missing: %v", err)
	}
}

func TestPreviewErrorPaths(t *testing.T) {
	// Missing typst (empty PATH) -> actionable error, exit 1.
	t.Setenv("PATH", t.TempDir())
	_, _, err := runRoot(t, "preview", "--dir", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "Typst not found") {
		t.Errorf("expected Typst-not-found error, got %v", err)
	}

	// Typst present but no main.typ -> init guidance.
	fakeDir := writeFakeTypst(t)
	t.Setenv("PATH", fakeDir)
	_, _, err = runRoot(t, "preview", "--dir", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "main.typ") {
		t.Errorf("expected main.typ error, got %v", err)
	}
}
