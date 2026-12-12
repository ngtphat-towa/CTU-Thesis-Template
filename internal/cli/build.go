package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/document"
)

type buildOpts struct {
	dir    string
	output string
}

func init() { registerCmd(newBuildCmd) }

func newBuildCmd(root *cobra.Command) {
	var o buildOpts
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Generate the final thesis PDF",
		Long: `Compile the thesis to PDF (default: output/thesis.pdf).

Configuration is validated first and Typst is invoked for you —
you never need raw typst commands.`,
		Example: `  ctu-thesis build
  ctu-thesis build --output final/thesis.pdf`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			fmt.Fprintln(out, "Building your thesis...")
			pdf, err := document.Build(document.BuildOptions{Dir: o.dir, Output: o.output})
			if err != nil {
				return err
			}
			fmt.Fprintln(out, "  [OK] Configuration loaded and validated")
			fmt.Fprintln(out, "  [OK] Document compiled")
			fmt.Fprintf(out, "\nPDF generated:\n  %s\n", pdf)
			return nil
		},
	}
	cmd.Flags().StringVar(&o.dir, "dir", ".", "project directory")
	cmd.Flags().StringVar(&o.output, "output", "", "output PDF path (default: output/thesis.pdf)")
	root.AddCommand(cmd)
}
