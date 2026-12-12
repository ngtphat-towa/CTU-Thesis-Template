// Package environment detects the host writing environment (OS, Typst,
// fonts) and can install Typst at user level with explicit consent.
// Detection is fully injectable for tests.
package environment

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// MinTypstVersion is the oldest supported Typst release.
var MinTypstVersion = []int{0, 12, 0}

// Deps abstracts every host interaction Probe/Install need.
type Deps struct {
	GOOS      string
	GOARCH    string
	FindTypst func() string // path to typst binary, "" if not found
	Run       func(name string, args ...string) (string, error)
	ListFonts func() ([]string, error)
	Download  func(url, dest string) error // HTTP GET to file
	HomeDir   func() (string, error)
}

// DefaultDeps returns real host-backed dependencies.
func DefaultDeps() Deps {
	return Deps{
		GOOS:   runtime.GOOS,
		GOARCH: runtime.GOARCH,
		FindTypst: func() string {
			if p, err := exec.LookPath("typst"); err == nil {
				return p
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return ""
			}
			for _, cand := range []string{
				filepath.Join(home, ".local", "bin", "typst"),
				filepath.Join(home, ".local", "bin", "typst.exe"),
			} {
				if _, err := os.Stat(cand); err == nil {
					return cand
				}
			}
			return ""
		},
		Run: func(name string, args ...string) (string, error) {
			b, err := exec.Command(name, args...).Output()
			return string(b), err
		},
		ListFonts: listFontsReal,
		Download:  downloadReal,
		HomeDir:   os.UserHomeDir,
	}
}

func listFontsReal() ([]string, error) {
	out, err := exec.Command("fc-list", ":family").Output()
	if err != nil {
		return nil, err
	}
	var fonts []string
	for _, l := range strings.Split(string(out), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			fonts = append(fonts, l)
		}
	}
	return fonts, nil
}

// TypstInfo describes the detected Typst installation.
type TypstInfo struct {
	Found       bool
	Path        string
	Version     string
	VersionOK   bool
	UpgradeHint string
}

// Report is a full environment probe.
type Report struct {
	OS             string
	Arch           string
	Typst          TypstInfo
	Fonts          []string
	TimesAvailable bool
	Ready          bool
}

var versionRe = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

// ParseVersion extracts [major minor patch] from `typst --version` output.
func ParseVersion(out string) ([]int, bool) {
	m := versionRe.FindStringSubmatch(out)
	if m == nil {
		return nil, false
	}
	v := make([]int, 3)
	for i := 1; i <= 3; i++ {
		n, _ := strconv.Atoi(m[i])
		v[i-1] = n
	}
	return v, true
}

// VersionOK reports whether v >= MinTypstVersion.
func VersionOK(v []int) bool {
	for i := range MinTypstVersion {
		if v[i] > MinTypstVersion[i] {
			return true
		}
		if v[i] < MinTypstVersion[i] {
			return false
		}
	}
	return true
}

// Probe inspects the environment without modifying anything.
func Probe(d Deps) Report {
	r := Report{OS: d.GOOS, Arch: d.GOARCH}
	if p := d.FindTypst(); p != "" {
		r.Typst.Found = true
		r.Typst.Path = p
		if out, err := d.Run(p, "--version"); err == nil {
			if v, ok := ParseVersion(out); ok {
				r.Typst.Version = fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
				r.Typst.VersionOK = VersionOK(v)
				if !r.Typst.VersionOK {
					r.Typst.UpgradeHint = fmt.Sprintf("Typst %s is too old; need >= %d.%d.%d",
						r.Typst.Version, MinTypstVersion[0], MinTypstVersion[1], MinTypstVersion[2])
				}
			}
		}
	}
	if fonts, err := d.ListFonts(); err == nil {
		r.Fonts = fonts
		for _, f := range fonts {
			if strings.Contains(strings.ToLower(f), "times new roman") {
				r.TimesAvailable = true
				break
			}
		}
	}
	r.Ready = r.Typst.Found && r.Typst.VersionOK
	return r
}

// ManualInstructions returns OS-appropriate Typst install guidance.
func ManualInstructions(goos string) string {
	switch goos {
	case "windows":
		return "Install Typst on Windows: download from https://github.com/typst/typst/releases (windows-msvc.zip), extract typst.exe into a folder on your PATH — or use the Typst web app at https://typst.app."
	case "darwin":
		return "Install Typst on macOS: download from https://github.com/typst/typst/releases (apple-darwin.tar.gz), or `brew install typst` — or use the Typst web app at https://typst.app."
	default:
		return "Install Typst on Linux: download from https://github.com/typst/typst/releases (linux-musl.tar.xz), extract the typst binary into ~/.local/bin — or use the Typst web app at https://typst.app."
	}
}
