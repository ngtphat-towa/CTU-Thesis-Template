package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/project"
)

func TestIsTerminalStdinInTests(t *testing.T) {
	// go test stdin is a pipe, not a terminal.
	if isTerminalStdin() {
		t.Skip("stdin is a terminal in this environment")
	}
}

func TestPreviewRunsAndCleansLock(t *testing.T) {
	fakeDir := t.TempDir()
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
			"echo watching main.typ\r\n" +
			"echo x>\"%last%\"\r\n" +
			"exit /b 0\r\n"
		if err := os.WriteFile(filepath.Join(fakeDir, "typst.cmd"), []byte(script), 0o644); err != nil {
			t.Fatal(err)
		}
	} else {
		script := "#!/bin/sh\n" +
			"if [ \"$1\" = \"--version\" ]; then echo 'typst 0.12.0 (fake)'; exit 0; fi\n" +
			"last=''; for a in \"$@\"; do last=\"$a\"; done\n" +
			"printf '%%PDF-fake' > \"$last\"\n" +
			"echo watching main.typ\n" +
			"exit 0\n"
		if err := os.WriteFile(filepath.Join(fakeDir, "typst"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", fakeDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	dir := filepath.Join(t.TempDir(), "proj")
	if _, err := project.Create(project.CreateOptions{Dir: dir, Config: config.Defaults("en")}); err != nil {
		t.Fatal(err)
	}
	out, _, err := runRoot(t, "preview", "--dir", dir)
	if err != nil {
		t.Fatalf("preview with fake watch: %v (%s)", err, out)
	}
	if !strings.Contains(out, "Previewing") {
		t.Errorf("unexpected preview output:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, ".ctu-thesis", "preview.lock")); !os.IsNotExist(err) {
		t.Error("lock file should be removed after preview exits")
	}
}
