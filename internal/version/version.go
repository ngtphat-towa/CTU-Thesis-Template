// Package version holds the four independent version identities of the
// CTU Thesis ecosystem: CLI, template, config schema, academic ruleset.
package version

import "fmt"

// Overridable at release time via -ldflags -X (GoReleaser stamps CLI only).
var (
	CLI      = "0.2.0-dev"
	Template = "1.1.1"
	Schema   = "1"
	Ruleset  = "ctu-primary/1"
)

// All renders every version identity, one per line.
func All() string {
	return fmt.Sprintf("ctu-thesis (CLI)     %s\ntemplate version      %s\nconfig schema         %s\nacademic ruleset      %s\n",
		CLI, Template, Schema, Ruleset)
}
