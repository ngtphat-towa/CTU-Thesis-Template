package environment

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManualInstructionsPerOS(t *testing.T) {
	for _, goos := range []string{"windows", "darwin", "linux", "plan9"} {
		s := ManualInstructions(goos)
		if !strings.Contains(s, "typst.app") {
			t.Errorf("%s instructions missing web-app fallback: %q", goos, s)
		}
	}
	if !strings.Contains(ManualInstructions("windows"), "typst.exe") {
		t.Error("windows instructions should mention typst.exe")
	}
	if !strings.Contains(ManualInstructions("darwin"), "brew") {
		t.Error("darwin instructions should mention brew")
	}
}

func TestInstallTypstErrors(t *testing.T) {
	// Unknown platform.
	d := fakeDeps()
	d.GOOS, d.GOARCH = "plan9", "amd64"
	if _, err := InstallTypst(d, t.TempDir(), nil); err == nil {
		t.Error("expected unsupported platform error")
	}
	// Download failure propagates.
	d = fakeDeps()
	d.GOOS, d.GOARCH = "darwin", "arm64"
	d.Download = func(string, string) error { return errors.New("network down") }
	if _, err := InstallTypst(d, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), "network down") {
		t.Errorf("expected download error propagation, got %v", err)
	}
	// Garbage archive -> extract error.
	d.Download = func(_ string, dest string) error {
		return os.WriteFile(dest, []byte("not a gzip"), 0o644)
	}
	if _, err := InstallTypst(d, t.TempDir(), nil); err == nil {
		t.Error("expected extract error for garbage archive")
	}
}

func TestDownloadReal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			_, _ = w.Write([]byte("payload"))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	dir := t.TempDir()
	okPath := filepath.Join(dir, "ok.bin")
	if err := downloadReal(srv.URL+"/ok", okPath); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(okPath)
	if string(b) != "payload" {
		t.Errorf("downloaded %q", b)
	}
	if err := downloadReal(srv.URL+"/missing", filepath.Join(dir, "x.bin")); err == nil {
		t.Error("expected 404 error")
	}
}
