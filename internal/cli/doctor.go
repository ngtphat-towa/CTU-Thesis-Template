package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/environment"
)

func init() { registerCmd(newDoctorCmd) }

// printReport renders a probe report; returns readiness.
func printReport(out interface{ Write([]byte) (int, error) }, r environment.Report) bool {
	fmt.Fprintf(out, "CTU Thesis environment\n\n")
	fmt.Fprintf(out, "  Operating system: %s/%s\n", r.OS, r.Arch)
	if r.Typst.Found {
		mark := "[OK]"
		if !r.Typst.VersionOK {
			mark = "[FAIL]"
		}
		fmt.Fprintf(out, "  %s Typst %s (%s)\n", mark, r.Typst.Version, r.Typst.Path)
		if r.Typst.UpgradeHint != "" {
			fmt.Fprintf(out, "       %s\n", r.Typst.UpgradeHint)
		}
	} else {
		fmt.Fprintf(out, "  [FAIL] Typst not found\n")
	}
	if r.TimesAvailable {
		fmt.Fprintf(out, "  [OK] Times New Roman font detected\n")
	} else {
		fmt.Fprintf(out, "  [WARN] Times New Roman font not detected (Typst will substitute; install the font legally or use the Typst web app)\n")
	}
	if r.Ready {
		fmt.Fprintf(out, "\nResult: environment ready\n")
	} else {
		fmt.Fprintf(out, "\nResult: environment NOT ready\n")
	}
	return r.Ready
}

func newDoctorCmd(root *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose the writing environment (read-only)",
		Long: `Check operating system, Typst installation/version, and fonts.
Doctor never modifies your system. Run "ctu-thesis setup" to fix problems.`,
		Example: `  ctu-thesis doctor`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			r := environment.Probe(environment.DefaultDeps())
			ready := printReport(cmd.OutOrStdout(), r)
			if !ready {
				fmt.Fprintln(cmd.OutOrStdout(), "\n"+environment.ManualInstructions(r.OS))
				fmt.Fprintln(cmd.OutOrStdout(), "Or run: ctu-thesis setup")
				return fmt.Errorf("environment not ready")
			}
			return nil
		},
	}
	root.AddCommand(cmd)
}
