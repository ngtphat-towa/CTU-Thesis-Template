package validation

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	bibKeyRe = regexp.MustCompile(`(?m)^@\w+\s*\{\s*([^,\s]+)`)
	labelRe  = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9_:\-]*)>`)
)

// stripCode removes fenced code blocks, inline code spans and // comments
// so @tokens inside samples (e.g. Vue @click, Python @app.post) are not
// mistaken for citations.
func stripCode(s string) string {
	var b strings.Builder
	inFence := false
	for _, line := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		// Remove inline code spans on this line.
		for {
			open := strings.Index(line, "`")
			if open < 0 {
				break
			}
			close := strings.Index(line[open+1:], "`")
			if close < 0 {
				break
			}
			line = line[:open] + line[open+1+close+1:]
		}
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return b.String()
}

// scanTypFiles visits every project .typ file (skipping generated dirs).
func scanTypFiles(dir string, fn func(rel, content string)) {
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".typ") {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if strings.HasPrefix(rel, ".ctu-thesis") || strings.HasPrefix(rel, "output") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		fn(filepath.ToSlash(rel), string(b))
		return nil
	})
}

// citedKeys returns trimmed citation keys → first file citing them.
// Typst label cross-references (@fig-…, @tab-…) are NOT citations; the
// caller filters them using definedLabels.
func citedKeys(dir string) map[string]string {
	cited := map[string]string{}
	scanTypFiles(dir, func(rel, content string) {
		s := stripCode(content)
		for i := 0; i < len(s); i++ {
			if s[i] != '@' {
				continue
			}
			if i > 0 {
				prev := s[i-1]
				if prev == '_' || prev == '.' || (prev >= 'a' && prev <= 'z') || (prev >= 'A' && prev <= 'Z') || (prev >= '0' && prev <= '9') {
					continue
				}
			}
			j := i + 1
			start := j
			for j < len(s) {
				c := s[j]
				if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == ':' || c == '-' {
					j++
				} else {
					break
				}
			}
			if j > start {
				key := strings.TrimRight(s[start:j], ":")
				if _, ok := cited[key]; !ok {
					cited[key] = rel
				}
				i = j
			}
		}
	})
	return cited
}

func definedLabels(dir string) map[string]bool {
	labels := map[string]bool{}
	scanTypFiles(dir, func(_, content string) {
		for _, m := range labelRe.FindAllStringSubmatch(content, -1) {
			labels[m[1]] = true
		}
	})
	return labels
}

func validateReferences(dir string) []Result {
	b, err := os.ReadFile(filepath.Join(dir, "backmatter", "bibliography.bib"))
	if err != nil {
		return nil // structure validator reported it
	}
	defined := map[string]bool{}
	for _, m := range bibKeyRe.FindAllStringSubmatch(string(b), -1) {
		defined[m[1]] = true
	}
	labels := definedLabels(dir)
	cited := citedKeys(dir)
	var out []Result
	for key, file := range cited {
		if defined[key] || labels[key] {
			continue // bibliography entry or Typst label cross-reference
		}
		out = append(out, Result{
			RuleID: "references.citation.missing", Severity: SeverityError, File: file,
			Message:    "citation @" + key + " has no entry in backmatter/bibliography.bib",
			Suggestion: "Add the BibTeX entry or fix the key; see: ctu-thesis guide missing-references",
		})
	}
	for key := range defined {
		if _, ok := cited[key]; !ok {
			out = append(out, Result{
				RuleID: "references.bibliography.unused", Severity: SeverityInfo, File: "backmatter/bibliography.bib",
				Message:    "bibliography entry @" + key + " is never cited",
				Suggestion: "Cite it in the text or remove it; see: ctu-thesis guide bibliography",
			})
		}
	}
	return out
}
