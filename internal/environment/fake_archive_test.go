package environment

import (
	"archive/tar"
	"compress/gzip"
	"os"
)

// makeFakeTarGz writes a minimal tar.gz containing a fake typst binary.
func makeFakeTarGz(dest string) error {
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	defer gz.Close()
	tw := tar.NewWriter(gz)
	defer tw.Close()
	body := []byte("fake-typst-binary")
	hdr := &tar.Header{Name: "typst-aarch64-apple-darwin/typst", Mode: 0o755, Size: int64(len(body))}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err = tw.Write(body)
	return err
}
