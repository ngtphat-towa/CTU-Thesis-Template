// Package update checks for and installs newer (or explicitly chosen
// older) ctu-thesis releases from GitHub Releases, verifying SHA256SUMS
// before replacing the running executable.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/environment"
)

// Doer abstracts HTTP GET for tests.
type Doer interface {
	Do(*http.Request) (*http.Response, error)
}

// Updater resolves and installs releases for one repo/platform.
type Updater struct {
	Client      Doer
	Repo        string // default ngtphat-towa/CTU-Thesis-Template
	APIBase     string // default https://api.github.com/repos/{Repo}/releases
	ReleaseBase string // default https://github.com/{Repo}/releases
	GOOS        string
	GOARCH      string
}

// New returns a production Updater for the given platform.
func New(goos, goarch string) *Updater {
	return &Updater{Repo: "ngtphat-towa/CTU-Thesis-Template", GOOS: goos, GOARCH: goarch}
}

func (u *Updater) client() Doer {
	if u.Client != nil {
		return u.Client
	}
	return http.DefaultClient
}

func (u *Updater) repo() string {
	if u.Repo != "" {
		return u.Repo
	}
	return "ngtphat-towa/CTU-Thesis-Template"
}

func (u *Updater) apiBase() string {
	if u.APIBase != "" {
		return u.APIBase
	}
	return "https://api.github.com/repos/" + u.repo() + "/releases"
}

func (u *Updater) releaseBase() string {
	if u.ReleaseBase != "" {
		return u.ReleaseBase
	}
	return "https://github.com/" + u.repo() + "/releases"
}

// ParseVersion parses "v1.2.3" / "1.2.3" into [3]int.
func ParseVersion(s string) ([3]int, bool) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "v"))
	// Strip pre-release/build suffixes for comparison purposes.
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var v [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		v[i] = n
	}
	return v, true
}

// CompareVersions returns -1/0/+1 for a vs b.
func CompareVersions(a, b string) int {
	av, aok := ParseVersion(a)
	bv, bok := ParseVersion(b)
	if !aok || !bok {
		return strings.Compare(a, b)
	}
	for i := 0; i < 3; i++ {
		if av[i] != bv[i] {
			if av[i] < bv[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Relation classifies target relative to current: "update", "downgrade", "same".
func Relation(current, target string) string {
	c := CompareVersions(target, current)
	switch {
	case c > 0:
		return "update"
	case c < 0:
		return "downgrade"
	default:
		return "same"
	}
}

// Latest returns the latest release version (without leading v).
func (u *Updater) Latest(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.apiBase()+"/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "ctu-thesis-update")
	resp, err := u.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("check latest release: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("check latest release: HTTP %d", resp.StatusCode)
	}
	var body struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("parse latest release: %w", err)
	}
	v := strings.TrimPrefix(body.TagName, "v")
	if v == "" {
		return "", fmt.Errorf("latest release response has no tag_name")
	}
	return v, nil
}

// AssetName returns the GoReleaser archive name for version/platform.
func (u *Updater) AssetName(version string) string {
	ext := ".tar.gz"
	if u.GOOS == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("ctu-thesis_%s_%s_%s%s", version, u.GOOS, u.GOARCH, ext)
}

func (u *Updater) download(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "ctu-thesis-update")
	resp, err := u.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// Install downloads version (verifying SHA256SUMS), extracts the binary,
// and replaces exePath atomically. On any failure exePath is untouched.
func (u *Updater) Install(ctx context.Context, version, exePath string) error {
	version = strings.TrimPrefix(version, "v")
	asset := u.AssetName(version)
	base := u.releaseBase() + "/download/v" + version
	data, err := u.download(ctx, base+"/"+asset)
	if err != nil {
		return fmt.Errorf("download release archive: %w", err)
	}
	sums, err := u.download(ctx, base+"/SHA256SUMS")
	if err != nil {
		return fmt.Errorf("download SHA256SUMS: %w", err)
	}
	want, ok := parseSums(string(sums), asset)
	if !ok {
		return fmt.Errorf("no SHA256SUMS entry for %s; refusing unverified install", asset)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); !strings.EqualFold(got, want) {
		return fmt.Errorf("checksum mismatch for %s (expected %s, got %s); refusing to install", asset, want, got)
	}

	tmp, err := os.MkdirTemp("", "ctu-update-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	archivePath := filepath.Join(tmp, asset)
	if err := os.WriteFile(archivePath, data, 0o644); err != nil {
		return err
	}
	binName := "ctu-thesis"
	if u.GOOS == "windows" {
		binName = "ctu-thesis.exe"
	}
	staged := filepath.Join(tmp, binName)
	if err := environment.ExtractBinary(archivePath, binName, staged); err != nil {
		return fmt.Errorf("extract release archive: %w", err)
	}
	return ReplaceBinary(staged, exePath, u.GOOS)
}

func parseSums(text, asset string) (string, bool) {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && strings.TrimPrefix(fields[1], "*") == asset {
			return fields[0], true
		}
	}
	return "", false
}
