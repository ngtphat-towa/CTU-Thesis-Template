// Package template reports template-version status of a project.
// It never modifies project files in v1 (report-only).
package template

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/version"
)

// Status describes installed vs bundled template versions.
type Status struct {
	Dir             string
	Installed       string
	InstalledFound  bool
	Bundled         string
	UpdateAvailable bool
	Changes         []string
	Warnings        []string
}

// MarkerPath returns the template-version marker path for dir.
func MarkerPath(dir string) string {
	return filepath.Join(dir, ".ctu-thesis", "template-version")
}

// parseVersion parses "x.y.z" into [3]int; ok=false if malformed.
func parseVersion(s string) ([3]int, bool) {
	parts := strings.Split(strings.TrimSpace(s), ".")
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

func compare(a, b [3]int) int {
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

// changesBetween lists user-visible changes for known version hops,
// accumulating entries for every hop in (from, to].
func changesBetween(from, to string) []string {
	fv, fok := parseVersion(from)
	tv, tok := parseVersion(to)
	if !fok || !tok {
		return []string{"See CHANGELOG.md for template changes"}
	}
	hops := []struct {
		at      [3]int
		changes []string
	}{
		{[3]int{1, 1, 0}, []string{
			"Added commitment (cam đoan) page",
			"Added second-language abstract page",
		}},
		{[3]int{1, 1, 1}, []string{
			"Fixed list of figures/tables entries running together on one line",
		}},
	}
	var out []string
	for _, h := range hops {
		if compare(h.at, fv) > 0 && compare(h.at, tv) <= 0 {
			out = append(out, h.changes...)
		}
	}
	if len(out) == 0 {
		return []string{"See CHANGELOG.md for template changes"}
	}
	return out
}

// StatusOf inspects dir's template marker against the bundled version.
func StatusOf(dir string) Status {
	st := Status{Dir: dir, Bundled: version.Template}
	b, err := os.ReadFile(MarkerPath(dir))
	if err != nil {
		st.Warnings = append(st.Warnings, "template version marker not found, project may predate CLI versioning; run 'ctu-thesis init' to stamp it (existing files are preserved)")
		return st
	}
	st.Installed = strings.TrimSpace(string(b))
	st.InstalledFound = true
	iv, okI := parseVersion(st.Installed)
	bv, okB := parseVersion(st.Bundled)
	if !okI || !okB {
		st.Warnings = append(st.Warnings, fmt.Sprintf("unparseable template version %q", st.Installed))
		return st
	}
	if compare(bv, iv) > 0 {
		st.UpdateAvailable = true
		st.Changes = changesBetween(st.Installed, st.Bundled)
	}
	return st
}
