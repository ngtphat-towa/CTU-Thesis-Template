package project

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/assets"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
)

func cfgFor(lang string) *config.Thesis {
	c := config.Defaults(lang)
	c.Student.Name = "Nguyễn Văn Ăn"
	c.Student.StudentID = "B2026001"
	c.Thesis.Title = "Smoke Thesis"
	return c
}

func TestCreateEnglishAndVietnamese(t *testing.T) {
	for _, lang := range []string{"en", "vi"} {
		dir := filepath.Join(t.TempDir(), "my-thesis-"+lang)
		res, err := Create(CreateOptions{Dir: dir, Config: cfgFor(lang)})
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		for _, req := range assets.RequiredFiles() {
			if _, err := os.Stat(filepath.Join(dir, req)); err != nil {
				t.Errorf("%s: missing %q", lang, req)
			}
		}
		if len(res.Created) == 0 {
			t.Errorf("%s: Created empty", lang)
		}
		loaded, err := config.Load(filepath.Join(dir, "thesis.toml"))
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Thesis.Language != lang || loaded.Student.Name != "Nguyễn Văn Ăn" {
			t.Errorf("%s: config mismatch %+v", lang, loaded.Student)
		}
		if typst, err := exec.LookPath("typst"); err == nil {
			out := filepath.Join(dir, "thesis.pdf")
			cmd := exec.Command(typst, "compile", filepath.Join(dir, "main.typ"), out)
			cmd.Dir = dir
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%s compile: %v\n%s", lang, err, b)
			}
		}
	}
}

func TestCreateRefusesExistingDirAndDryRun(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "exists")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(CreateOptions{Dir: dir, Config: cfgFor("en")}); err == nil {
		t.Error("expected refusal for existing non-empty dir")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "keep.txt")); string(b) != "keep" {
		t.Error("existing file was modified")
	}

	dry := filepath.Join(base, "dry")
	res, err := Create(CreateOptions{Dir: dry, Config: cfgFor("en"), DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if !res.DryRun || len(res.Created) == 0 {
		t.Errorf("dry-run result wrong: %+v", res)
	}
	if _, err := os.Stat(dry); !os.IsNotExist(err) {
		t.Error("dry-run must not create the directory")
	}
}

func TestCreateNilConfig(t *testing.T) {
	if _, err := Create(CreateOptions{Dir: filepath.Join(t.TempDir(), "x")}); err == nil {
		t.Error("expected error for nil config")
	}
}

func TestCreateForceOverwrites(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "proj")
	if _, err := Create(CreateOptions{Dir: dir, Config: cfgFor("en")}); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, "stale.txt")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Create(CreateOptions{Dir: dir, Config: cfgFor("vi"), Force: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("force recreate should remove stale files")
	}
	loaded, err := config.Load(filepath.Join(dir, "thesis.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Thesis.Language != "vi" {
		t.Errorf("force recreate language = %q", loaded.Thesis.Language)
	}
}

func TestInitIdempotentAndPreservesConfig(t *testing.T) {
	dir := t.TempDir()
	res, err := Init(dir, cfgFor("vi"))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) == 0 {
		t.Fatal("first init created nothing")
	}
	before, _ := os.ReadFile(filepath.Join(dir, "thesis.toml"))
	res2, err := Init(dir, cfgFor("en")) // different cfg must NOT overwrite
	if err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(dir, "thesis.toml"))
	if string(before) != string(after) {
		t.Error("second init overwrote thesis.toml")
	}
	if !strings.Contains(string(after), "Nguyễn") || strings.Contains(string(after), `language = "en"`) {
		t.Error("thesis.toml changed on second init")
	}
	if len(res2.Created) != 0 {
		t.Errorf("second init created %v, want none", res2.Created)
	}
}
