package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/environment"
	"github.com/phatngth-dev/CTU-Thesis-Template/internal/update"
)

func TestPrintReportBranches(t *testing.T) {
	cases := []struct {
		name      string
		rep       environment.Report
		wantReady bool
		wantSub   string
	}{
		{"ready with times", environment.Report{
			OS: "linux", Arch: "amd64", TimesAvailable: true, Ready: true,
			Typst: environment.TypstInfo{Found: true, Path: "/usr/bin/typst", Version: "0.12.0", VersionOK: true},
		}, true, "environment ready"},
		{"old typst", environment.Report{
			OS: "linux", Arch: "amd64",
			Typst: environment.TypstInfo{Found: true, Path: "/usr/bin/typst", Version: "0.11.0", UpgradeHint: "too old"},
		}, false, "too old"},
		{"missing typst", environment.Report{OS: "windows", Arch: "amd64"}, false, "Typst not found"},
	}
	for _, c := range cases {
		var b strings.Builder
		if got := printReport(&b, c.rep); got != c.wantReady {
			t.Errorf("%s: ready=%v want %v", c.name, got, c.wantReady)
		}
		if !strings.Contains(b.String(), c.wantSub) {
			t.Errorf("%s: output missing %q:\n%s", c.name, c.wantSub, b.String())
		}
	}
}

func fakeReleaseServer(t *testing.T, version string) *httptest.Server {
	t.Helper()
	// Build archive matching this platform's asset name.
	u := &update.Updater{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH}
	asset := u.AssetName(version)
	binName := "ctu-thesis"
	if runtime.GOOS == "windows" {
		binName = "ctu-thesis.exe"
	}
	var payload []byte
	if runtime.GOOS == "windows" {
		payload = []byte("fake-windows-binary")
		// zip path handled below via extension check in handler is overkill;
		// windows CI reaches here only via this test on windows runners:
		// serve a zip built with archive/zip in that case.
		payload = makeZip(t, binName, []byte("fake-windows-binary"))
	} else {
		payload = makeTarGzBytes(t, binName, []byte("fake-binary"))
	}
	sum := sha256.Sum256(payload)
	sums := hex.EncodeToString(sum[:]) + "  " + asset + "\n"
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v` + version + `"}`))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/SHA256SUMS") {
			_, _ = w.Write([]byte(sums))
			return
		}
		_, _ = w.Write(payload)
	})
	return httptest.NewServer(mux)
}

func makeTarGzBytes(t *testing.T, binName string, body []byte) []byte {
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
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func makeZip(t *testing.T, binName string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(binName)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUpdateInstallsViaCommand(t *testing.T) {
	srv := fakeReleaseServer(t, "9.9.9")
	defer srv.Close()
	prevFactory, prevExe := updaterFactory, executablePath
	t.Cleanup(func() { updaterFactory, executablePath = prevFactory, prevExe })
	updaterFactory = func() *update.Updater {
		return &update.Updater{
			Client:      srv.Client(),
			APIBase:     srv.URL + "/releases",
			ReleaseBase: srv.URL,
			GOOS:        runtime.GOOS,
			GOARCH:      runtime.GOARCH,
		}
	}
	exe := filepath.Join(t.TempDir(), "ctu-thesis")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	executablePath = func() (string, error) { return exe, nil }

	out, _, err := runRoot(t, "update", "--no-input")
	if err != nil {
		t.Fatalf("update install: %v (%s)", err, out)
	}
	if !strings.Contains(out, "[OK] Updated") {
		t.Errorf("unexpected output:\n%s", out)
	}
	b, _ := os.ReadFile(exe)
	if !strings.Contains(string(b), "fake") {
		t.Errorf("binary not replaced: %q", b)
	}
}
