package assets

import (
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// copyEmbed materializes the embedded template into dir (a project root).
func copyEmbed(t *testing.T, dir string) {
	t.Helper()
	err := fs.WalkDir(FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		dst := filepath.Join(dir, p)
		if d.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		in, err := FS().Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		out, err := os.Create(dst)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatalf("copy embed: %v", err)
	}
}

func compile(t *testing.T, typst, dir, out string) {
	t.Helper()
	cmd := exec.Command(typst, "compile", filepath.Join(dir, "main.typ"), out)
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("typst compile %s: %v\n%s", out, err, b)
	}
}

func rewriteToml(t *testing.T, dir string, fn func(string) string) {
	t.Helper()
	p := filepath.Join(dir, "thesis.toml")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(fn(string(b))), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestEmbeddedTemplateCompiles compiles the canonical template in English,
// Vietnamese, and with a missing localized field (synthesis fallback).
// Skipped (NOT passed) when typst is unavailable.
func TestEmbeddedTemplateCompiles(t *testing.T) {
	typst, err := exec.LookPath("typst")
	if err != nil {
		t.Skip("typst not found — compile checks NOT run")
	}
	dir := t.TempDir()
	copyEmbed(t, dir)
	compile(t, typst, dir, filepath.Join(dir, "en.pdf"))

	rewriteToml(t, dir, func(s string) string {
		return strings.Replace(s, `language = "en"`, `language = "vi"`, 1)
	})
	compile(t, typst, dir, filepath.Join(dir, "vi.pdf"))

	// Missing vi keywords: synthesis must fall back to the primary locale.
	rewriteToml(t, dir, func(s string) string {
		lines := strings.Split(s, "\n")
		out := lines[:0]
		for _, l := range lines {
			if strings.Contains(l, "từ khóa 1") {
				continue
			}
			out = append(out, l)
		}
		return strings.Join(out, "\n")
	})
	compile(t, typst, dir, filepath.Join(dir, "vi-missing.pdf"))
}
