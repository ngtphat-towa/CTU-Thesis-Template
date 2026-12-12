package update

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// ReplaceBinary atomically replaces dst with the file at src.
// Unix: stage a copy beside dst, chmod, rename over.
// Windows: rename dst aside first (running exe cannot be overwritten),
// rename src into place, then remove the old copy; restore on failure.
func ReplaceBinary(src, dst, goos string) error {
	if goos == "windows" {
		return replaceWindows(src, dst)
	}
	dir := filepath.Dir(dst)
	tmp, err := os.CreateTemp(dir, ".ctu-thesis-new-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	in, err := os.Open(src)
	if err != nil {
		tmp.Close()
		return err
	}
	_, err = io.Copy(tmp, in)
	in.Close()
	if err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return fmt.Errorf("replace executable: %w", err)
	}
	return nil
}

func replaceWindows(src, dst string) error {
	old := dst + ".old"
	_ = os.Remove(old)
	if err := os.Rename(dst, old); err != nil {
		return fmt.Errorf("set aside current executable: %w", err)
	}
	if err := copyFile(src, dst); err != nil {
		_ = os.Rename(old, dst) // best-effort restore
		return fmt.Errorf("install new executable: %w", err)
	}
	_ = os.Remove(old)
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
