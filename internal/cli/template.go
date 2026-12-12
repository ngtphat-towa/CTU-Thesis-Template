package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/template"
)

type templateOpts struct {
	dir string
}

func init() { registerCmd(newTemplateCmd) }

func newTemplateCmd(root *cobra.Command) {
	var o templateOpts
	cmd := &cobra.Command{
		Use:   "template",
		Short: "Inspect template version and updates",
		Long: `Show the template version installed in this project vs the version
bundled with this CLI. Bare "template" is shorthand for "template status".

Template upgrades are never applied automatically in this version —
your files are reported on, never silently overwritten.`,
		Example: `  ctu-thesis template status`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runTemplateStatus(cmd, o.dir)
		},
	}
	status := &cobra.Command{
		Use:   "status",
		Short: "Show installed vs bundled template version",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runTemplateStatus(cmd, o.dir)
		},
	}
	upgrade := &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade project template (not yet available)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), "Template upgrade is not available in this version yet.")
			fmt.Fprintln(cmd.OutOrStdout(), "Your thesis files have NOT been modified.")
			fmt.Fprintln(cmd.OutOrStdout(), "Run 'ctu-thesis template status' to see available updates; manual migration guidance will appear here in a future release.")
			return ErrSilent
		},
	}
	cmd.AddCommand(status, upgrade)
	cmd.PersistentFlags().StringVar(&o.dir, "dir", ".", "project directory")
	root.AddCommand(cmd)
}

func runTemplateStatus(cmd *cobra.Command, dir string) error {
	st := template.StatusOf(dir)
	out := cmd.OutOrStdout()
	fmt.Fprint(out, "CTU Thesis template status\n\n")
	if st.InstalledFound {
		fmt.Fprintf(out, "  Installed template: %s\n", st.Installed)
	} else {
		fmt.Fprintln(out, "  Installed template: unknown")
	}
	fmt.Fprintf(out, "  Bundled template:   %s\n", st.Bundled)
	for _, w := range st.Warnings {
		fmt.Fprintf(out, "  [WARN] %s\n", w)
	}
	if st.UpdateAvailable {
		fmt.Fprintln(out, "\nAn update is available:")
		for _, c := range st.Changes {
			fmt.Fprintf(out, "  - %s\n", c)
		}
		fmt.Fprintln(out, "\nYour thesis files will not be modified automatically.")
	} else if st.InstalledFound {
		fmt.Fprintln(out, "\nYour template is up to date.")
	}
	return nil
}
