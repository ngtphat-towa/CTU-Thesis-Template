package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
)

type configureOpts struct {
	configFlags
	dir     string
	noInput bool
}

func init() { registerCmd(newConfigureCmd) }

func newConfigureCmd(root *cobra.Command) {
	var o configureOpts
	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Configure thesis metadata in thesis.toml",
		Long: `Edit thesis.toml: interactively (wizard on a terminal) or with flags.

  ctu-thesis configure
  ctu-thesis configure --no-input --title "New Title" --language vi

With --no-input you must pass at least one flag to change.`,
		Example: `  ctu-thesis configure --no-input --student-name "Nguyen Van A" --student-id B2026001`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			path := filepath.Join(o.dir, "thesis.toml")
			var cfg *config.Thesis
			if _, err := os.Stat(path); err == nil {
				loaded, err := config.Load(path)
				if err != nil {
					return err
				}
				cfg = loaded
			} else {
				cfg = o.defaultsWithFlags()
			}

			changed := o.anyChanged(cmd)
			if interactive(o.noInput) && !changed {
				if err := runWizard(cfg); err != nil {
					return err
				}
			} else if !changed {
				return fmt.Errorf("%w: nothing to configure — pass flags (e.g. --title) or run interactively", ErrUsage)
			} else {
				o.applyTo(cfg)
			}

			if issues := cfg.Validate(); config.HasErrors(issues) {
				return fmt.Errorf("invalid configuration (%s unchanged):\n%s", path, formatIssues(issues))
			}
			if err := config.Save(path, cfg); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "[OK] Configuration saved: %s\n", path)
			return nil
		},
	}
	o.register(cmd)
	cmd.Flags().StringVar(&o.dir, "dir", ".", "project directory containing thesis.toml")
	cmd.Flags().BoolVar(&o.noInput, "no-input", false, "do not prompt; require flags")
	root.AddCommand(cmd)
}
