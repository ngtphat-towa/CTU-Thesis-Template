package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/config"
)

type localeOpts struct {
	dir string
}

func init() { registerCmd(newLocaleCmd) }

func newLocaleCmd(root *cobra.Command) {
	var o localeOpts
	cmd := &cobra.Command{
		Use:   "locale",
		Short: "Show or change the project language (localization)",
		Long: `Show the thesis language configured in thesis.toml, or change it
with "locale set en|vi". Changing the language switches captions,
headings and front matter on the next build; localized fields that are
empty fall back to the other locale instead of breaking the compile.`,
		Example: `  ctu-thesis locale
  ctu-thesis locale set vi`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadProjectConfig(o.dir)
			if err != nil {
				return err
			}
			loc := cfg.LocaleFor(cfg.Thesis.Language)
			name := "English"
			if cfg.Thesis.Language == "vi" {
				name = "Tiếng Việt"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Language: %s (%s)\n", cfg.Thesis.Language, name)
			fmt.Fprintf(cmd.OutOrStdout(), "Degree: %s\nMajor: %s\n", loc.Degree, loc.Major)
			fmt.Fprintln(cmd.OutOrStdout(), "Change with: ctu-thesis locale set en|vi")
			return nil
		},
	}
	set := &cobra.Command{
		Use:   "set <en|vi>",
		Short: "Set the project language",
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 1 || (args[0] != "en" && args[0] != "vi") {
				return fmt.Errorf("%w: usage: locale set en|vi", ErrUsage)
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadProjectConfig(o.dir)
			if err != nil {
				return err
			}
			cfg.Thesis.Language = args[0]
			if issues := cfg.Validate(); config.HasErrors(issues) {
				return fmt.Errorf("invalid configuration:\n%s", formatIssues(issues))
			}
			path := filepath.Join(o.dir, "thesis.toml")
			if err := config.Save(path, cfg); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "[OK] Language set to %s in %s\n", args[0], path)
			return nil
		},
	}
	cmd.AddCommand(set)
	cmd.PersistentFlags().StringVar(&o.dir, "dir", ".", "project directory")
	root.AddCommand(cmd)
}

func loadProjectConfig(dir string) (*config.Thesis, error) {
	path := filepath.Join(dir, "thesis.toml")
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("%s not found (run 'ctu-thesis init' first)", path)
	}
	return config.Load(path)
}
