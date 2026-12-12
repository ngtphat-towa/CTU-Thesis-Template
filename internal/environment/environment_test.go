package environment

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func fakeDeps() Deps {
	return Deps{
		GOOS: "linux", GOARCH: "amd64",
		FindTypst: func() string { return "" },
		Run:       func(string, ...string) (string, error) { return "", errors.New("nope") },
		ListFonts: func() ([]string, error) { return nil, nil },
		HomeDir:   func() (string, error) { return os.TempDir(), nil },
	}
}

func TestProbeMissingTypst(t *testing.T) {
	r := Probe(fakeDeps())
	if r.Typst.Found || r.Ready {
		t.Errorf("expected not found/not ready: %+v", r)
	}
}

func TestProbeVersionGates(t *testing.T) {
	mk := func(ver string) Deps {
		d := fakeDeps()
		d.FindTypst = func() string { return "/fake/typst" }
		d.Run = func(_ string, _ ...string) (string, error) { return "typst " + ver + " (abc)\n", nil }
		d.ListFonts = func() ([]string, error) { return []string{"Times New Roman"}, nil }
		return d
	}
	r := Probe(mk("0.11.0"))
	if r.Typst.Found != true || r.Typst.VersionOK || r.Ready {
		t.Errorf("0.11 must not be OK: %+v", r.Typst)
	}
	if r.Typst.UpgradeHint == "" {
		t.Error("expected upgrade hint for old typst")
	}
	r = Probe(mk("0.12.0"))
	if !r.Typst.VersionOK || !r.Ready || !r.TimesAvailable {
		t.Errorf("0.12 + Times must be ready: %+v", r)
	}
	r = Probe(mk("0.13.1"))
	if !r.Ready {
		t.Errorf("0.13 must be OK: %+v", r.Typst)
	}
}

func TestInstallTypstUsesAssetAndExtracts(t *testing.T) {
	deps := fakeDeps()
	deps.GOOS, deps.GOARCH = "darwin", "arm64" // .tar.gz asset matches fake writer
	var gotURL string
	deps.Download = func(url, dest string) error {
		gotURL = url
		return makeFakeTarGz(dest)
	}
	dst := filepath.Join(t.TempDir(), "bin")
	got, err := InstallTypst(deps, dst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(gotURL, "typst-aarch64-apple-darwin.tar.gz") {
		t.Errorf("unexpected asset URL %q", gotURL)
	}
	if got != filepath.Join(dst, "typst") {
		t.Errorf("unexpected install path %q", got)
	}
	b, err := os.ReadFile(got)
	if err != nil || string(b) != "fake-typst-binary" {
		t.Errorf("installed content wrong: %q err=%v", b, err)
	}
	if runtime.GOOS != "windows" {
		fi, _ := os.Stat(got)
		if fi.Mode()&0o100 == 0 {
			t.Error("installed binary not executable")
		}
	}
}

func TestReleaseAssetMatrix(t *testing.T) {
	cases := map[string]string{
		"windows/amd64": "typst-x86_64-pc-windows-msvc.zip",
		"windows/arm64": "typst-aarch64-pc-windows-msvc.zip",
		"linux/arm64":   "typst-aarch64-unknown-linux-musl.tar.xz",
		"darwin/arm64":  "typst-aarch64-apple-darwin.tar.gz",
	}
	for k, want := range cases {
		parts := strings.Split(k, "/")
		got, _, err := TypstReleaseAsset(parts[0], parts[1])
		if err != nil || got != want {
			t.Errorf("%s: got %q err=%v want %q", k, got, err, want)
		}
	}
	if _, _, err := TypstReleaseAsset("plan9", "amd64"); err == nil {
		t.Error("expected error for unknown platform")
	}
}
