// Package assets exposes the canonical embedded thesis template.
//
// This tree (templates/default) is the SINGLE source of truth for thesis
// template content. Typst source must never be duplicated into Go string
// literals or into the Bash/PowerShell generators (which are removed).
package assets

import (
	"embed"
	"io/fs"
)

//go:embed all:templates/default
var embedded embed.FS

const root = "templates/default"

// FS returns the embedded template tree rooted at the project root
// (paths like "main.typ", "template/ctu-styles.typ").
func FS() fs.FS {
	sub, err := fs.Sub(embedded, root)
	if err != nil {
		// embed.FS + constant prefix: cannot fail in practice.
		panic(err)
	}
	return sub
}

// RequiredFiles lists files every generated project must contain.
// The test suite asserts the embed tree satisfies this list.
func RequiredFiles() []string {
	return []string{
		"main.typ",
		"thesis.toml",
		"template/config.typ",
		"template/ctu-styles.typ",
		"template/i18n.typ",
		"frontmatter/cover.typ",
		"frontmatter/inner-cover.typ",
		"frontmatter/evaluation.typ",
		"frontmatter/acknowledgements.typ",
		"frontmatter/table-of-contents.typ",
		"frontmatter/list-of-figures.typ",
		"frontmatter/list-of-tables.typ",
		"frontmatter/abbreviations.typ",
		"frontmatter/abstract.typ",
		"frontmatter/abstract-alt.typ",
		"frontmatter/commitment.typ",
		"backmatter/bibliography.bib",
		"backmatter/appendices.typ",
		"images/logo/CTU_logo.png",
	}
}
