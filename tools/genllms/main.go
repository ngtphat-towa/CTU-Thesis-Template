// Command genllms generates llms.txt and llms-full.txt (English) at the
// root of the built MkDocs site, from the canonical documentation sources
// in nav order. It replaces the former Python MkDocs hook.
package main

import (
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type config struct {
	SiteURL string `yaml:"site_url"`
	Nav     []any  `yaml:"nav"`
}

type page struct {
	navTitle string
	rel      string // source path relative to docs/, default-language file
}

func walkNav(items []any, out *[]page) {
	for _, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		for title, val := range m {
			switch v := val.(type) {
			case string:
				*out = append(*out, page{navTitle: title, rel: v})
			case []any:
				walkNav(v, out)
			}
		}
	}
}

var mdLinkRe = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
var noiseRe = regexp.MustCompile("[*_`>#]")

func firstParagraph(body string) string {
	var lines []string
	inFence := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "#") || strings.HasPrefix(s, "<!--") {
			if len(lines) > 0 {
				break
			}
			continue
		}
		if s == "" {
			if len(lines) > 0 {
				break
			}
			continue
		}
		if strings.HasPrefix(s, "!") || strings.HasPrefix(s, "|") || strings.HasPrefix(s, "-") ||
			strings.HasPrefix(s, "* ") || strings.HasPrefix(s, ">") || strings.HasPrefix(s, "```") {
			if len(lines) > 0 {
				break
			}
			continue
		}
		lines = append(lines, s)
	}
	text := mdLinkRe.ReplaceAllString(strings.Join(lines, " "), "$1")
	text = strings.TrimSpace(noiseRe.ReplaceAllString(text, ""))
	if len(text) > 220 {
		return text[:220] + "…"
	}
	return text
}

func firstHeading(body string) string {
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(line[2:])
		}
	}
	return ""
}

// enSource returns the English source path for a default-language rel path.
func enSource(docsDir, rel string) string {
	en := strings.TrimSuffix(rel, ".md") + ".en.md"
	if _, err := os.Stat(filepath.Join(docsDir, en)); err == nil {
		return en
	}
	return rel
}

// destURI converts a source rel path to its directory-URL destination.
func destURI(rel string) string {
	if rel == "index.md" {
		return ""
	}
	dir := path.Dir(rel)
	base := path.Base(rel)
	if base == "index.md" {
		return dir + "/"
	}
	return strings.TrimSuffix(rel, ".md") + "/"
}

func main() {
	siteDir := flag.String("site-dir", "site", "built site directory (root)")
	docsDir := flag.String("docs-dir", "docs", "documentation source directory")
	cfgPath := flag.String("config", "mkdocs.yml", "MkDocs config path")
	flag.Parse()

	raw, err := os.ReadFile(*cfgPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var cfg config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var pages []page
	walkNav(cfg.Nav, &pages)
	siteURL := strings.TrimRight(cfg.SiteURL, "/")

	var llms strings.Builder
	llms.WriteString("# CTU Thesis Template\n\n")
	llms.WriteString("> CTU Thesis CLI documentation (English): create, configure, validate, preview " +
		"and build a Can Tho University graduation thesis with Typst. " +
		"Vietnamese documentation is the site default under / and mirrors these pages under /en/.\n\n")
	llms.WriteString("## Pages\n\n")

	var full strings.Builder
	full.WriteString("# CTU Thesis Template, full documentation (English)\n\n")
	full.WriteString("Generated from the canonical MkDocs sources by tools/genllms.\n")

	type entry struct{ title, dest, url, summary string }
	var viEntries []entry
	for _, p := range pages {
		srcRel := enSource(*docsDir, p.rel)
		body, err := os.ReadFile(filepath.Join(*docsDir, srcRel))
		if err != nil {
			fmt.Fprintf(os.Stderr, "warn: cannot read %s: %v\n", srcRel, err)
			continue
		}
		title := firstHeading(string(body))
		if title == "" {
			title = p.navTitle
		}
		dest := destURI(p.rel)
		url := siteURL + "/" + dest
		summary := firstParagraph(string(body))
		if summary != "" {
			fmt.Fprintf(&llms, "- [%s](%s): %s\n", title, url, summary)
		} else {
			fmt.Fprintf(&llms, "- [%s](%s)\n", title, url)
		}
		fmt.Fprintf(&full, "\n\n## %s (%s)\n\n%s", title, dest, body)

		// Vietnamese (site-default) counterpart for the references section.
		if vb, err := os.ReadFile(filepath.Join(*docsDir, p.rel)); err == nil {
			vt := firstHeading(string(vb))
			if vt == "" {
				vt = p.navTitle
			}
			viEntries = append(viEntries, entry{title: vt, dest: dest, url: url, summary: firstParagraph(string(vb))})
		}
	}
	if len(viEntries) > 0 {
		llms.WriteString("\n## Tiếng Việt (ngôn ngữ mặc định của trang)\n\n")
		for _, e := range viEntries {
			if e.summary != "" {
				fmt.Fprintf(&llms, "- [%s](%s): %s\n", e.title, e.url, e.summary)
			} else {
				fmt.Fprintf(&llms, "- [%s](%s)\n", e.title, e.url)
			}
		}
	}
	llms.WriteString("\nNote: Vietnamese is the site default language; English mirrors live under /en/. " +
		"Formatting presets are defaults, departments/advisors vary; automated validation never guarantees university acceptance.\n")

	if err := os.MkdirAll(*siteDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*siteDir, "llms.txt"), []byte(llms.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(*siteDir, "llms-full.txt"), []byte(full.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("genllms: wrote llms.txt + llms-full.txt (%d pages)\n", len(pages))
}
