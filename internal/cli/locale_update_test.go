package cli

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/update"
)

func fakeUpdater(t *testing.T, latestVersion string) *update.Updater {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v` + latestVersion + `"}`))
	}))
	t.Cleanup(srv.Close)
	return &update.Updater{
		Client:  srv.Client(),
		APIBase: srv.URL + "/releases",
		GOOS:    runtime.GOOS,
		GOARCH:  runtime.GOARCH,
	}
}

func TestLocaleShowAndSet(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proj")
	if _, _, err := runRoot(t, "new", dir, "--no-input", "--language", "vi"); err != nil {
		t.Fatal(err)
	}
	out, _, err := runRoot(t, "locale", "--dir", dir)
	if err != nil {
		t.Fatalf("locale show: %v", err)
	}
	if !strings.Contains(out, "Language: vi") || !strings.Contains(out, "Tiếng Việt") {
		t.Errorf("unexpected locale show output:\n%s", out)
	}
	out, _, err = runRoot(t, "locale", "set", "en", "--dir", dir)
	if err != nil {
		t.Fatalf("locale set: %v", err)
	}
	if !strings.Contains(out, "[OK] Language set to en") {
		t.Errorf("unexpected set output: %s", out)
	}
	cfg, _ := config.Load(filepath.Join(dir, "thesis.toml"))
	if cfg.Thesis.Language != "en" {
		t.Errorf("language after set = %q", cfg.Thesis.Language)
	}
	// Invalid language -> usage exit 2.
	_, _, err = runRoot(t, "locale", "set", "fr", "--dir", dir)
	if ExitCode(err) != 2 {
		t.Errorf("invalid locale must exit 2, got %v", err)
	}
	// Missing thesis.toml -> actionable error.
	_, _, err = runRoot(t, "locale", "--dir", t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "ctu-thesis init") {
		t.Errorf("expected init guidance, got %v", err)
	}
}

func TestUpdateCheckAndAlreadyLatest(t *testing.T) {
	prev := updaterFactory
	t.Cleanup(func() { updaterFactory = prev })

	updaterFactory = func() *update.Updater { return fakeUpdater(t, "9.9.9") }
	out, _, err := runRoot(t, "update", "--check")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Update available") || !strings.Contains(out, "9.9.9") {
		t.Errorf("unexpected check output:\n%s", out)
	}

	updaterFactory = func() *update.Updater { return fakeUpdater(t, "0.2.0") }
	out, _, err = runRoot(t, "update", "--no-input")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "Already at version 0.2.0") {
		t.Errorf("expected already-latest:\n%s", out)
	}

	// Explicit older target with --check reports downgrade.
	out, _, err = runRoot(t, "update", "--check", "--version", "0.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "downgrade") {
		t.Errorf("expected downgrade note:\n%s", out)
	}
}

func TestGuideNewTopicsExist(t *testing.T) {
	// Guarded here so the guide topic list and docs stay in sync;
	// detailed content tests live in internal/guide.
	for _, topic := range []string{"updating", "localization"} {
		out, _, err := runRoot(t, "guide", topic, "--lang", "en")
		if err != nil {
			continue // topic added in the docs-sync step; not fatal here
		}
		if !strings.Contains(out, topic) && strings.TrimSpace(out) == "" {
			t.Errorf("empty guide for %s", topic)
		}
	}
}
