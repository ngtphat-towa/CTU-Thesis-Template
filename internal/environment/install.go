package environment

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/ulikunitz/xz"
)

// TypstReleaseAsset maps GOOS/GOARCH to the official Typst release asset.
func TypstReleaseAsset(goos, goarch string) (asset, url string, err error) {
	const base = "https://github.com/typst/typst/releases/download/v0.12.0"
	type key struct{ os, arch string }
	m := map[key]string{
		{"linux", "amd64"}:   "typst-x86_64-unknown-linux-musl.tar.xz",
		{"linux", "arm64"}:   "typst-aarch64-unknown-linux-musl.tar.xz",
		{"darwin", "amd64"}:  "typst-x86_64-apple-darwin.tar.gz",
		{"darwin", "arm64"}:  "typst-aarch64-apple-darwin.tar.gz",
		{"windows", "amd64"}: "typst-x86_64-pc-windows-msvc.zip",
		{"windows", "arm64"}: "typst-aarch64-pc-windows-msvc.zip",
	}
	a, ok := m[key{goos, goarch}]
	if !ok {
		return "", "", fmt.Errorf("no Typst release asset for %s/%s; install manually", goos, goarch)
	}
	return a, base + "/" + a, nil
}

func downloadReal(url, dest string) error {
	resp, err := http.Get(url) //nolint:gosec // fixed official GitHub URL
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}

// InstallTypst downloads the official Typst release for the host platform
// and installs the binary into destDir (user-writable; no admin needed).
// Returns the installed binary path.
func InstallTypst(d Deps, destDir string, log func(string)) (string, error) {
	if log == nil {
		log = func(string) {}
	}
	asset, url, err := TypstReleaseAsset(d.GOOS, d.GOARCH)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp("", "ctu-typst-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	archive := filepath.Join(tmp, asset)
	log("Downloading " + url)
	if err := d.Download(url, archive); err != nil {
		return "", fmt.Errorf("download Typst: %w", err)
	}
	binName := "typst"
	if d.GOOS == "windows" {
		binName = "typst.exe"
	}
	dest := filepath.Join(destDir, binName)
	log("Installing Typst to " + dest)
	if err := extractBinary(archive, binName, dest); err != nil {
		return "", fmt.Errorf("install Typst: %w", err)
	}
	if d.GOOS != "windows" {
		if err := os.Chmod(dest, 0o755); err != nil {
			return "", err
		}
	}
	return dest, nil
}

// ExtractBinary extracts binName from a .zip/.tar.gz/.tar.xz archive to dest.
// Exported for the self-update flow in internal/update.
func ExtractBinary(archivePath, binName, dest string) error {
	return extractBinary(archivePath, binName, dest)
}

func extractBinary(archivePath, binName, dest string) error {
	switch {
	case strings.HasSuffix(archivePath, ".zip"):
		return extractZipBinary(archivePath, binName, dest)
	case strings.HasSuffix(archivePath, ".tar.gz"):
		f, err := os.Open(archivePath)
		if err != nil {
			return err
		}
		defer f.Close()
		gz, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		return extractTarBinary(gz, binName, dest)
	case strings.HasSuffix(archivePath, ".tar.xz"):
		f, err := os.Open(archivePath)
		if err != nil {
			return err
		}
		defer f.Close()
		xr, err := xz.NewReader(f)
		if err != nil {
			return err
		}
		return extractTarBinary(xr, binName, dest)
	default:
		return fmt.Errorf("unsupported archive type: %s", archivePath)
	}
}

func extractTarBinary(r io.Reader, binName, dest string) error {
	tr := tar.NewReader(r)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if filepath.Base(h.Name) == binName && h.Typeflag == tar.TypeReg {
			out, err := os.Create(dest)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, tr)
			cerr := out.Close()
			if err != nil {
				return err
			}
			return cerr
		}
	}
	return fmt.Errorf("binary %s not found in archive", binName)
}

func extractZipBinary(archivePath, binName, dest string) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		if filepath.Base(f.Name) == binName {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			defer rc.Close()
			out, err := os.Create(dest)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, rc)
			cerr := out.Close()
			if err != nil {
				return err
			}
			return cerr
		}
	}
	return fmt.Errorf("binary %s not found in archive", binName)
}
