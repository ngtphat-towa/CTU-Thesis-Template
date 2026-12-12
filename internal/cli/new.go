package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/project"
)

type newOpts struct {
	configFlags
	noInput bool
	dryRun  bool
	force   bool
}

func init() { registerCmd(newNewCmd) }

func newNewCmd(root *cobra.Command) {
	var o newOpts
	cmd := &cobra.Command{
		Use:   "new <dir>",
		Short: "Create a new thesis project",
		Long: `Create a complete thesis project from the embedded CTU template.

Without flags on an interactive terminal, a wizard asks for your details.
Use --no-input with flags for scripting:

  ctu-thesis new my-thesis --no-input --language vi \
      --student-name "Nguyen Van A" --student-id B2026001 \
      --title "My Thesis"`,
		Example: `  ctu-thesis new my-thesis
  ctu-thesis new my-thesis --no-input --language en --title "My Thesis"`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 {
				return fmt.Errorf("%w: new requires exactly one <dir> argument", ErrUsage)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := o.defaultsWithFlags()
			if interactive(o.noInput) {
				if err := runWizard(cfg); err != nil {
					return err
				}
			}
			res, err := project.Create(project.CreateOptions{
				Dir: args[0], Config: cfg, DryRun: o.dryRun, Force: o.force,
			})
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if o.dryRun {
				fmt.Fprintf(out, "Dry run: would create %d files at %s\n", len(res.Created), res.Dir)
				return nil
			}
			fmt.Fprintf(out, "[OK] Created thesis project at %s (%d files)\n", res.Dir, len(res.Created))
			fmt.Fprintf(out, "Next steps:\n  cd %s\n  ctu-thesis check\n  ctu-thesis preview\n", res.Dir)
			return nil
		},
	}
	o.register(cmd)
	cmd.Flags().BoolVar(&o.noInput, "no-input", false, "do not prompt; use flags/defaults")
	cmd.Flags().BoolVar(&o.dryRun, "dry-run", false, "show what would be created, write nothing")
	cmd.Flags().BoolVar(&o.force, "force", false, "overwrite an existing non-empty directory")
	root.AddCommand(cmd)
}
