package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckCommand(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proj")
	if _, _, err := runRoot(t, "new", dir, "--no-input", "--title", "Check Me"); err != nil {
		t.Fatal(err)
	}
	out, _, err := runRoot(t, "check", "--dir", dir, "--no-compile")
	if err != nil {
		t.Fatalf("check on fresh project: %v\n%s", err, out)
	}
	if !strings.Contains(out, "CTU THESIS VALIDATION") {
		t.Errorf("missing header:\n%s", out)
	}
	if !strings.Contains(out, "content.abstract.placeholder") {
		t.Errorf("expected placeholder warning:\n%s", out)
	}
	if !strings.Contains(out, "cannot guarantee university acceptance") {
		t.Errorf("missing advisor disclaimer:\n%s", out)
	}

	// Strict mode: placeholder warning must fail.
	_, _, err = runRoot(t, "check", "--dir", dir, "--no-compile", "--strict")
	if ExitCode(err) != 1 {
		t.Errorf("strict check must exit 1, got err=%v", err)
	}

	// Broken project: missing main.typ must fail non-strict.
	if err := os.Remove(filepath.Join(dir, "main.typ")); err != nil {
		t.Fatal(err)
	}
	out, _, err = runRoot(t, "check", "--dir", dir, "--no-compile")
	if ExitCode(err) != 1 {
		t.Errorf("broken project must exit 1, got err=%v out=%s", err, out)
	}
	if !strings.Contains(out, "structure.missing") {
		t.Errorf("expected structure.missing:\n%s", out)
	}
}
