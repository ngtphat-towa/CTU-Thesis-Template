package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
)

func TestNewNoInput(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my-thesis")
	out, errb, err := runRoot(t, "new", dir, "--no-input",
		"--student-name", "Nguyễn Văn Ăn",
		"--student-id", "B2026001",
		"--title", "Smoke Thesis",
		"--language", "vi")
	if err != nil {
		t.Fatalf("new failed: %v (stderr: %s)", err, errb)
	}
	if !strings.Contains(out, "[OK] Created thesis project") {
		t.Errorf("unexpected output: %s", out)
	}
	cfg, err := config.Load(filepath.Join(dir, "thesis.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Student.Name != "Nguyễn Văn Ăn" || cfg.Thesis.Language != "vi" {
		t.Errorf("config mismatch: %+v", cfg.Student)
	}
	if _, err := os.Stat(filepath.Join(dir, "images/logo/CTU_logo.png")); err != nil {
		t.Errorf("logo missing: %v", err)
	}
}

func TestNewDryRunAndRefusal(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "dry")
	out, _, err := runRoot(t, "new", dir, "--no-input", "--dry-run")
	if err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	if !strings.Contains(out, "Dry run") {
		t.Errorf("expected dry-run output, got %q", out)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Error("dry-run created directory")
	}

	// Second create into same (now populated) dir must refuse.
	if _, _, err := runRoot(t, "new", dir, "--no-input"); err != nil {
		t.Fatal(err)
	}
	_, _, err = runRoot(t, "new", dir, "--no-input")
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("expected refusal, got %v", err)
	}
}

func TestConfigureFlagsAndUsage(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runRoot(t, "new", dir, "--no-input", "--title", "Old"); err != nil {
		t.Fatal(err)
	}
	// --no-input without flags -> usage error (exit 2)
	_, _, err := runRoot(t, "configure", "--dir", dir, "--no-input")
	if ExitCode(err) != 2 {
		t.Errorf("expected exit 2, got err=%v", err)
	}
	// Flag change persists.
	out, _, err := runRoot(t, "configure", "--dir", dir, "--no-input",
		"--title", "New Title", "--language", "vi")
	if err != nil {
		t.Fatalf("configure: %v", err)
	}
	if !strings.Contains(out, "Configuration saved") {
		t.Errorf("unexpected output %q", out)
	}
	cfg, _ := config.Load(filepath.Join(dir, "thesis.toml"))
	if cfg.Thesis.Title != "New Title" || cfg.Thesis.Language != "vi" {
		t.Errorf("configure did not persist: %+v", cfg.Thesis)
	}
	// Invalid value rejected, file unchanged.
	_, _, err = runRoot(t, "configure", "--dir", dir, "--no-input", "--language", "fr")
	if err == nil {
		t.Fatal("expected validation error for language=fr")
	}
	cfg2, _ := config.Load(filepath.Join(dir, "thesis.toml"))
	if cfg2.Thesis.Language != "vi" {
		t.Error("failed configure modified thesis.toml")
	}
}

func TestInitCommand(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "init-here")
	out, _, err := runRoot(t, "init", "--dir", dir, "--no-input", "--language", "vi")
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	if !strings.Contains(out, "Initialized") {
		t.Errorf("unexpected output %q", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "thesis.toml")); err != nil {
		t.Errorf("thesis.toml missing after init: %v", err)
	}
}
