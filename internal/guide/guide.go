// Package guide provides embedded student guidance in English and Vietnamese.
package guide

import (
	"embed"
	"strings"
)

//go:embed content/en.md content/vi.md
var content embed.FS

var topics = []string{
	"start",
	"project-structure",
	"configuration",
	"chapters",
	"headings",
	"paragraphs",
	"figures",
	"tables",
	"equations",
	"citations",
	"bibliography",
	"appendices",
	"formatting",
	"validation",
	"export",
	"submission",
	"compilation-errors",
	"fonts",
	"missing-references",
	"updating",
	"localization",
	"preview",
}

// Topics returns the guide topic names in their display order.
func Topics() []string {
	out := make([]string, len(topics))
	copy(out, topics)
	return out
}

// Render returns the body of the named topic. Vietnamese is selected when
// lang is "vi"; every other value selects English. The second result is
// false when the topic is unknown.
func Render(topic, lang string) (string, bool) {
	path := "content/en.md"
	if lang == "vi" {
		path = "content/vi.md"
	}
	data, err := content.ReadFile(path)
	if err != nil {
		return "", false
	}
	heading := "## " + topic
	var body []string
	found := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			if found {
				break
			}
			if trimmed == heading {
				found = true
			}
			continue
		}
		if found {
			body = append(body, line)
		}
	}
	if !found {
		return "", false
	}
	return strings.TrimSpace(strings.Join(body, "\n")), true
}
