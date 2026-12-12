package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func codes(issues []Issue) map[string]bool {
	m := map[string]bool{}
	for _, i := range issues {
		m[i.Code] = true
	}
	return m
}

func TestDefaultsValidateClean(t *testing.T) {
	for _, lang := range []string{"en", "vi"} {
		issues := Defaults(lang).Validate()
		if HasErrors(issues) {
			t.Errorf("Defaults(%q) has errors: %+v", lang, issues)
		}
	}
}

func TestValidateRules(t *testing.T) {
	cfg := Defaults("en")
	cfg.SchemaVersion = 99
	cfg.Thesis.Title = ""
	cfg.Thesis.Language = "fr"
	cfg.Student.Name = ""
	got := codes(cfg.Validate())
	for _, want := range []string{
		"config.schema.unsupported",
		"config.thesis.title.required",
		"config.thesis.language.invalid",
		"config.student.name.required",
	} {
		if !got[want] {
			t.Errorf("missing issue %q (got %v)", want, got)
		}
	}
}

func TestSaveLoadRoundTripVietnamese(t *testing.T) {
	cfg := Defaults("vi")
	cfg.Student.Name = "Nguyễn Văn Ăn"
	cfg.Thesis.Title = `Hệ thống "đặc biệt" $100%`
	cfg.Locales.Vi.Keywords = []string{"từ khóa một"}

	dir := t.TempDir()
	path := filepath.Join(dir, "thesis.toml")
	if err := Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), "Nguyễn Văn Ăn") {
		t.Errorf("saved TOML lost Vietnamese text:\n%s", b)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Student.Name != cfg.Student.Name || loaded.Thesis.Title != cfg.Thesis.Title {
		t.Errorf("round-trip mismatch: %+v", loaded)
	}
	// Deterministic: saving the loaded config yields identical bytes.
	path2 := filepath.Join(dir, "thesis2.toml")
	if err := Save(path2, loaded); err != nil {
		t.Fatal(err)
	}
	b2, _ := os.ReadFile(path2)
	if string(b) != string(b2) {
		t.Errorf("save not deterministic:\n---1---\n%s\n---2---\n%s", b, b2)
	}
}

func TestValidatePreferences(t *testing.T) {
	cfg := Defaults("en")
	cfg.Format.FontSizePt = 20
	cfg.Format.LeadingCm = 0.9
	got := codes(cfg.Validate())
	for _, want := range []string{"config.format.font_size.invalid", "config.format.leading_cm.invalid"} {
		if !got[want] {
			t.Errorf("missing issue %q (got %v)", want, got)
		}
	}
	cfg.Format.FontSizePt = 12.5
	cfg.Format.LeadingCm = 0.3
	if HasErrors(cfg.Validate()) {
		t.Errorf("valid preferences must not error: %+v", cfg.Validate())
	}
}

func TestLoadParseError(t *testing.T) {
	p := filepath.Join(t.TempDir(), "thesis.toml")
	if err := os.WriteFile(p, []byte("this is = = not toml [[["), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err == nil {
		t.Error("expected parse error")
	}
}

func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.toml")); err == nil {
		t.Error("expected error for missing file")
	}
}
