package cli

import (
	"os"
	"path/filepath"

	"fmt"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/project"
)

type initOpts struct {
	configFlags
	dir     string
	noInput bool
}

func init() { registerCmd(newInitCmd) }

func newInitCmd(root *cobra.Command) {
	var o initOpts
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize a thesis project in an existing directory",
		Long: `Initialize the current (or --dir) directory as a thesis project.
Missing template files are created; existing files — including your
thesis.toml — are never overwritten. Safe to run repeatedly.`,
		Example: `  ctu-thesis init
  ctu-thesis init --dir my-thesis --no-input --language vi`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := o.defaultsWithFlags()
			tomlPath := filepath.Join(o.dir, "thesis.toml")
			_, statErr := os.Stat(tomlPath)
			if interactive(o.noInput) && os.IsNotExist(statErr) {
				if err := runWizard(cfg); err != nil {
					return err
				}
			}
			res, err := project.Init(o.dir, cfg)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "[OK] Initialized %s: %d created, %d already present\n",
				o.dir, len(res.Created), len(res.Existing))
			fmt.Fprintf(out, "Next: ctu-thesis configure   then   ctu-thesis check\n")
			return nil
		},
	}
	o.register(cmd)
	cmd.Flags().StringVar(&o.dir, "dir", ".", "target directory")
	cmd.Flags().BoolVar(&o.noInput, "no-input", false, "do not prompt; use flags/defaults")
	root.AddCommand(cmd)
}
