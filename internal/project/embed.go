package project

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/assets"
)

func embeddedFS() fs.FS { return assets.FS() }

func walkFiles(src fs.FS, fn func(p string) error) error {
	return fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		return fn(filepath.ToSlash(p))
	})
}

func copyOne(src fs.FS, p, dst string) error {
	in, err := src.Open(p)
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
	_, err = io.Copy(out, in)
	cerr := out.Close()
	if err != nil {
		return err
	}
	return cerr
}
