package cli

import (
	"fmt"
	"path/filepath"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/environment"
)

type setupOpts struct {
	noInput bool
}

func init() { registerCmd(newSetupCmd) }

func newSetupCmd(root *cobra.Command) {
	var o setupOpts
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Prepare the writing environment (Typst + fonts check)",
		Long: `Check for Typst (>= 0.12.0) and the Times New Roman font.

On an interactive terminal, setup offers to install Typst into
~/.local/bin (no administrator rights, nothing downloaded without your
explicit confirmation). With --no-input it only checks and prints
manual instructions — it installs nothing.`,
		Example: `  ctu-thesis setup
  ctu-thesis setup --no-input`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			deps := environment.DefaultDeps()
			r := environment.Probe(deps)
			fmt.Fprintln(cmd.OutOrStdout(), "Checking your computer...")
			ready := printReport(cmd.OutOrStdout(), r)
			if ready {
				fmt.Fprintln(cmd.OutOrStdout(), "\nYour environment is ready!")
				return nil
			}
			fmt.Fprintln(cmd.OutOrStdout(), "\n"+environment.ManualInstructions(r.OS))

			if !interactive(o.noInput) {
				return fmt.Errorf("environment not ready (no changes made)")
			}

			// Interactive path: explicit consent before any download.
			var install bool
			err := huh.NewConfirm().
				Title("Install Typst into ~/.local/bin now? (user-level, no admin rights)").
				Value(&install).Run()
			if err != nil {
				return err
			}
			if !install {
				return fmt.Errorf("environment not ready (installation declined)")
			}
			home, err := deps.HomeDir()
			if err != nil {
				return err
			}
			destDir := filepath.Join(home, ".local", "bin")
			if deps.GOOS == "windows" {
				destDir = filepath.Join(home, "bin")
			}
			installed, err := environment.InstallTypst(deps, destDir, func(s string) {
				fmt.Fprintln(cmd.OutOrStdout(), " ", s)
			})
			if err != nil {
				return fmt.Errorf("install Typst failed: %w", err)
			}
			// Verify by running the installed binary.
			if out, err := deps.Run(installed, "--version"); err == nil {
				fmt.Fprintf(cmd.OutOrStdout(), "\n[OK] Typst installed: %s\n", out[:len(out)-1])
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "\n[OK] Typst installed at %s (add %s to your PATH)\n", installed, destDir)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Make sure %s is on your PATH.\nYour environment is ready!\n", destDir)
			return nil
		},
	}
	cmd.Flags().BoolVar(&o.noInput, "no-input", false, "check only; never prompt or install")
	root.AddCommand(cmd)
}
