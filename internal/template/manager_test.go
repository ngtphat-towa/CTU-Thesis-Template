package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/config"
	"github.com/phatngth-dev/CTU-Thesis-Template/internal/project"
	"github.com/phatngth-dev/CTU-Thesis-Template/internal/version"
)

func scaffold(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "proj")
	if _, err := project.Create(project.CreateOptions{Dir: dir, Config: config.Defaults("en")}); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestStatusUpToDate(t *testing.T) {
	dir := scaffold(t)
	st := StatusOf(dir)
	if !st.InstalledFound || st.Installed != version.Template {
		t.Errorf("installed = %q, want %q", st.Installed, version.Template)
	}
	if st.UpdateAvailable {
		t.Error("fresh project must be up to date")
	}
}

func TestStatusUpdateAvailable(t *testing.T) {
	dir := scaffold(t)
	if err := os.WriteFile(MarkerPath(dir), []byte("1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := StatusOf(dir)
	if !st.UpdateAvailable {
		t.Fatalf("expected update available: %+v", st)
	}
	joined := strings.Join(st.Changes, " ")
	if !strings.Contains(joined, "commitment") {
		t.Errorf("changes should mention commitment page: %v", st.Changes)
	}
	// Report-only: marker unchanged by StatusOf.
	b, _ := os.ReadFile(MarkerPath(dir))
	if string(b) != "1.0.0\n" {
		t.Errorf("StatusOf modified marker: %q", b)
	}
}

func TestStatusMissingMarker(t *testing.T) {
	dir := t.TempDir()
	st := StatusOf(dir)
	if st.InstalledFound || len(st.Warnings) == 0 {
		t.Errorf("expected warning for missing marker: %+v", st)
	}
}
