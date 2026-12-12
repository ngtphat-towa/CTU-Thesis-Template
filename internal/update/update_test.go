package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func makeTarGz(t *testing.T, binName string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	hdr := &tar.Header{Name: "pkg/" + binName, Mode: 0o755, Size: int64(len(body))}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func fakeGitHub(t *testing.T, version string, corrupt bool) *httptest.Server {
	t.Helper()
	asset := "ctu-thesis_" + version + "_linux_amd64.tar.gz"
	payload := makeTarGz(t, "ctu-thesis", []byte("new-binary-content"))
	sum := sha256.Sum256(payload)
	sumHex := hex.EncodeToString(sum[:])
	if corrupt {
		sumHex = "0000000000000000000000000000000000000000000000000000000000000000"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v` + version + `"}`))
	})
	mux.HandleFunc("/download/v"+version+"/"+asset, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	})
	mux.HandleFunc("/download/v"+version+"/SHA256SUMS", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(sumHex + "  " + asset + "\n"))
	})
	return httptest.NewServer(mux)
}

func testUpdater(srv *httptest.Server) *Updater {
	return &Updater{
		Client:      srv.Client(),
		Repo:        "test/repo",
		APIBase:     srv.URL + "/releases",
		ReleaseBase: srv.URL,
		GOOS:        "linux",
		GOARCH:      "amd64",
	}
}

func TestCompareAndRelation(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.0", "0.1.0", 1},
		{"0.1.0", "0.2.0", -1},
		{"v1.2.3", "1.2.3", 0},
		{"0.2.0-dev", "0.2.0", 0},
		{"2.0.0", "10.0.0", -1},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
	if Relation("0.1.0", "0.2.0") != "update" || Relation("0.2.0", "0.1.0") != "downgrade" || Relation("0.2.0", "v0.2.0") != "same" {
		t.Error("Relation classification wrong")
	}
}

func TestLatestAndInstall(t *testing.T) {
	srv := fakeGitHub(t, "0.3.0", false)
	defer srv.Close()
	u := testUpdater(srv)
	latest, err := u.Latest(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if latest != "0.3.0" {
		t.Fatalf("latest=%q", latest)
	}

	dir := t.TempDir()
	exe := filepath.Join(dir, "ctu-thesis")
	if err := os.WriteFile(exe, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := u.Install(context.Background(), "0.3.0", exe); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(exe)
	if string(b) != "new-binary-content" {
		t.Errorf("installed content = %q", b)
	}
	if runtime.GOOS != "windows" {
		fi, _ := os.Stat(exe)
		if fi.Mode()&0o100 == 0 {
			t.Error("installed binary not executable")
		}
	}
}

func TestInstallChecksumMismatchLeavesBinaryUntouched(t *testing.T) {
	srv := fakeGitHub(t, "0.3.0", true)
	defer srv.Close()
	u := testUpdater(srv)
	dir := t.TempDir()
	exe := filepath.Join(dir, "ctu-thesis")
	if err := os.WriteFile(exe, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := u.Install(context.Background(), "0.3.0", exe); err == nil {
		t.Fatal("expected checksum mismatch error")
	}
	b, _ := os.ReadFile(exe)
	if string(b) != "old-binary" {
		t.Errorf("binary was modified on failed install: %q", b)
	}
}

func TestLatestHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	u := testUpdater(srv)
	if _, err := u.Latest(context.Background()); err == nil {
		t.Error("expected HTTP error")
	}
}
