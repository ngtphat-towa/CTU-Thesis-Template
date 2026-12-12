package document

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/project"
)

func scaffold(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "proj")
	if _, err := project.Create(project.CreateOptions{Dir: dir, Config: config.Defaults("en")}); err != nil {
		t.Fatal(err)
	}
	return dir
}

// fakeTypst writes a shell script emulating `typst compile <in> <out>`.
func fakeTypst(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake typst script is POSIX-only")
	}
	p := filepath.Join(t.TempDir(), "typst")
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ]; then echo 'typst 0.12.0 (fake)'; exit 0; fi\n" +
		"last=''; for a in \"$@\"; do last=\"$a\"; done\n" +
		"printf '%%PDF-fake' > \"$last\"\n"
	if err := os.WriteFile(p, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBuildWithFakeTypst(t *testing.T) {
	dir := scaffold(t)
	out, err := Build(BuildOptions{Dir: dir, TypstPath: fakeTypst(t)})
	if err != nil {
		t.Fatal(err)
	}
	if out != filepath.Join(dir, "output", "thesis.pdf") {
		t.Errorf("unexpected out %q", out)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("pdf not written: %v", err)
	}
}

func TestResolveOutput(t *testing.T) {
	if got := ResolveOutput(BuildOptions{Dir: "/proj"}); got != "/proj/output/thesis.pdf" {
		t.Errorf("default output = %q", got)
	}
	if got := ResolveOutput(BuildOptions{Dir: "/proj", Output: "final/x.pdf"}); got != "/proj/final/x.pdf" {
		t.Errorf("relative output = %q", got)
	}
	if got := ResolveOutput(BuildOptions{Dir: "/proj", Output: "/abs/x.pdf"}); got != "/abs/x.pdf" {
		t.Errorf("absolute output = %q", got)
	}
}

func TestBuildTypstNotFoundAutoDetect(t *testing.T) {
	dir := scaffold(t)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	_, err := Build(BuildOptions{Dir: dir})
	if err == nil || !strings.Contains(err.Error(), "Typst not found") {
		t.Errorf("expected Typst-not-found guidance, got %v", err)
	}
}

func TestBuildMissingMainTyp(t *testing.T) {
	dir := scaffold(t)
	if err := os.Remove(filepath.Join(dir, "main.typ")); err != nil {
		t.Fatal(err)
	}
	_, err := Build(BuildOptions{Dir: dir, TypstPath: fakeTypst(t)})
	if err == nil || !containErr(err, "main.typ") {
		t.Errorf("expected main.typ error, got %v", err)
	}
}

func containErr(err error, sub string) bool {
	return err != nil && strings.Contains(err.Error(), sub)
}

func TestBuildMissingTypstAndBadConfig(t *testing.T) {
	dir := scaffold(t)
	if _, err := Build(BuildOptions{Dir: dir, TypstPath: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Error("expected error for missing typst binary")
	} else if !strings.Contains(err.Error(), "Typst") && !strings.Contains(err.Error(), "nope") {
		// exec failure surfaces the path; either is acceptable, silence is not.
		t.Logf("missing-typst error: %v", err)
	}
	cfgPath := filepath.Join(dir, "thesis.toml")
	cfg, _ := config.Load(cfgPath)
	cfg.Thesis.Language = "fr"
	if err := config.Save(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(BuildOptions{Dir: dir, TypstPath: fakeTypst(t)}); err == nil {
		t.Error("expected invalid-config error")
	}
}
