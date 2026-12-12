package cli

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/validation"
)

type checkOpts struct {
	dir       string
	strict    bool
	noCompile bool
}

func init() { registerCmd(newCheckCmd) }

var validatorGroups = []string{"structure", "config", "content", "references", "resources", "formatting", "compilation"}

func newCheckCmd(root *cobra.Command) {
	var o checkOpts
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Validate thesis structure, config, references and compilation",
		Long: `Validate the thesis project in --dir (default: current directory).

Severity: errors fail validation; warnings fail only with --strict.
Automated checks cannot guarantee university acceptance — always verify
the final format with your advisor.`,
		Example: `  ctu-thesis check
  ctu-thesis check --strict`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			results := validation.Run(validation.Options{
				Dir: o.dir, Strict: o.strict, Compile: !o.noCompile,
			})
			out := cmd.OutOrStdout()
			fmt.Fprint(out, "CTU THESIS VALIDATION\n\n")

			groupHasIssue := map[string]bool{}
			sevRank := map[string]int{validation.SeverityError: 0, validation.SeverityWarning: 1, validation.SeverityInfo: 2}
			sort.SliceStable(results, func(i, j int) bool {
				if sevRank[results[i].Severity] != sevRank[results[j].Severity] {
					return sevRank[results[i].Severity] < sevRank[results[j].Severity]
				}
				return results[i].RuleID < results[j].RuleID
			})
			for _, r := range results {
				group, _, _ := strings.Cut(r.RuleID, ".")
				if r.Severity != validation.SeverityInfo {
					groupHasIssue[group] = true
				}
				tag := "[INFO]"
				switch r.Severity {
				case validation.SeverityError:
					tag = "[FAIL]"
				case validation.SeverityWarning:
					tag = "[WARN]"
				}
				fmt.Fprintf(out, "  %s %s (%s): %s\n", tag, r.RuleID, r.File, r.Message)
				if r.Suggestion != "" {
					fmt.Fprintf(out, "         -> %s\n", r.Suggestion)
				}
			}
			for _, g := range validatorGroups {
				if !groupHasIssue[g] {
					fmt.Fprintf(out, "  [PASS] %s\n", g)
				}
			}
			e, w, _ := validation.Counts(results)
			fmt.Fprintf(out, "\nResult: %d error(s), %d warning(s)%s\n", e, w, strictSuffix(o.strict))
			fmt.Fprintln(out, "Note: automated checks cannot guarantee university acceptance; verify formatting with your advisor.")
			if validation.HasFailure(results, o.strict) {
				return ErrSilent
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&o.dir, "dir", ".", "project directory to validate")
	cmd.Flags().BoolVar(&o.strict, "strict", false, "treat warnings as failures")
	cmd.Flags().BoolVar(&o.noCompile, "no-compile", false, "skip the Typst compilation check")
	root.AddCommand(cmd)
}

func strictSuffix(strict bool) string {
	if strict {
		return " (strict)"
	}
	return ""
}
