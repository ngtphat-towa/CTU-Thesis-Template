package update

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUpdaterDefaults(t *testing.T) {
	u := &Updater{}
	if got := u.repo(); got != "ngtphat-towa/CTU-Thesis-Template" {
		t.Errorf("default repo = %q", got)
	}
	if got := u.apiBase(); got != "https://api.github.com/repos/ngtphat-towa/CTU-Thesis-Template/releases" {
		t.Errorf("default apiBase = %q", got)
	}
	if got := u.releaseBase(); got != "https://github.com/ngtphat-towa/CTU-Thesis-Template/releases" {
		t.Errorf("default releaseBase = %q", got)
	}
	if u.client() == nil {
		t.Error("default client must not be nil")
	}
}

func TestReplaceBinaryWindowsStyle(t *testing.T) {
	// The windows replace path (set aside, copy, remove old) is exercised
	// on every OS by passing goos explicitly; filesystem semantics suffice.
	dir := t.TempDir()
	dst := filepath.Join(dir, "ctu-thesis.exe")
	src := filepath.Join(dir, "new-binary")
	if err := os.WriteFile(dst, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceBinary(src, dst, "windows"); err != nil {
		t.Fatalf("windows-style replace: %v", err)
	}
	b, _ := os.ReadFile(dst)
	if string(b) != "new" {
		t.Errorf("dst content = %q", b)
	}
	if _, err := os.Stat(dst + ".old"); !os.IsNotExist(err) {
		t.Error("old binary backup should be removed")
	}
	// Missing source -> error, destination untouched.
	if err := ReplaceBinary(filepath.Join(dir, "missing"), dst, "windows"); err == nil {
		t.Error("expected error for missing source (windows path)")
	}
	b, _ = os.ReadFile(dst)
	if string(b) != "new" {
		t.Errorf("dst modified on failed replace: %q", b)
	}
	// copyFile error branch via unix replace with missing source.
	if err := ReplaceBinary(filepath.Join(dir, "missing"), filepath.Join(dir, "other"), "linux"); err == nil {
		t.Error("expected error for missing source (unix path)")
	}
}
