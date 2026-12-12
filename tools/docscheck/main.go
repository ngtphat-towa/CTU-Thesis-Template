// Command docscheck validates the built MkDocs site (stdlib only):
// EN/VI parity (default = VI unsuffixed, EN = .en.md), required build
// outputs, internal link resolution, and project base-path discipline.
// It replaces the former Python checker.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const basePrefix = "/CTU-Thesis-Template/"

var linkRe = regexp.MustCompile(`(?:href|src)="([^"]+)"`)

func checkParity(docsDir string) []string {
	var errs []string
	en := map[string]bool{}
	vi := map[string]bool{}
	_ = filepath.WalkDir(docsDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		if strings.HasSuffix(p, ".en.md") {
			en[strings.TrimSuffix(p, ".en.md")+".md"] = true
		} else {
			vi[p] = true
		}
		return nil
	})
	for p := range en {
		if !vi[p] {
			errs = append(errs, "missing VI (default) counterpart: "+p)
		}
	}
	for p := range vi {
		if !en[p] {
			errs = append(errs, "missing EN counterpart: "+p)
		}
	}
	return errs
}

func checkOutputs(site string) []string {
	var errs []string
	for _, rel := range []string{
		"index.html", "en/index.html", "llms.txt", "llms-full.txt", "search/search_index.json",
	} {
		if _, err := os.Stat(filepath.Join(site, rel)); err != nil {
			errs = append(errs, "missing build output: "+rel)
		}
	}
	return errs
}

func resolve(siteAbs, pageAbs, url string) string {
	u := strings.TrimSpace(url)
	if u == "" || strings.HasPrefix(u, "#") || strings.HasPrefix(u, "mailto:") ||
		strings.HasPrefix(u, "tel:") || strings.HasPrefix(u, "javascript:") {
		return ""
	}
	if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") {
		return ""
	}
	// Strip fragment/query.
	if i := strings.IndexAny(u, "#?"); i >= 0 {
		u = u[:i]
	}
	if u == "" {
		return ""
	}
	var target string
	if strings.HasPrefix(u, "/") {
		if !strings.HasPrefix(u, basePrefix) {
			return fmt.Sprintf("absolute path escapes project base %q: %s", basePrefix, url)
		}
		target = filepath.Join(siteAbs, strings.TrimPrefix(u, basePrefix))
	} else {
		target = filepath.Join(filepath.Dir(pageAbs), u)
		rel, err := filepath.Rel(siteAbs, target)
		if err != nil || strings.HasPrefix(rel, "..") {
			return "relative link escapes site dir: " + url
		}
	}
	if st, err := os.Stat(target); err == nil && st.IsDir() {
		target = filepath.Join(target, "index.html")
	}
	if _, err := os.Stat(target); err != nil {
		return "broken internal link: " + url
	}
	return ""
}

func checkLinks(site string) []string {
	var errs []string
	siteAbs, _ := filepath.Abs(site)
	_ = filepath.WalkDir(site, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") || len(errs) >= 30 {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		abs, _ := filepath.Abs(p)
		relPage, _ := filepath.Rel(siteAbs, abs)
		for _, m := range linkRe.FindAllStringSubmatch(string(b), -1) {
			if e := resolve(siteAbs, abs, m[1]); e != "" {
				errs = append(errs, fmt.Sprintf("%s: %s", relPage, e))
				if len(errs) >= 30 {
					return nil
				}
			}
		}
		return nil
	})
	return errs
}

func main() {
	siteDir := flag.String("site-dir", "site", "built site directory")
	docsDir := flag.String("docs-dir", "docs", "documentation source directory")
	flag.Parse()

	if _, err := os.Stat(*siteDir); err != nil {
		fmt.Fprintf(os.Stderr, "site dir not found: %s (build first: task docs:build)\n", *siteDir)
		os.Exit(1)
	}
	errs := checkParity(*docsDir)
	errs = append(errs, checkOutputs(*siteDir)...)
	errs = append(errs, checkLinks(*siteDir)...)
	if len(errs) > 0 {
		fmt.Println("docs check FAILED:")
		for _, e := range errs {
			fmt.Println("  -", e)
		}
		os.Exit(1)
	}
	fmt.Println("docs check OK (parity, required outputs, internal links, base path)")
}
