package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/config"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/guide"
)

type guideOpts struct {
	lang string
}

func init() { registerCmd(newGuideCmd) }

func newGuideCmd(root *cobra.Command) {
	var o guideOpts
	cmd := &cobra.Command{
		Use:   "guide [topic]",
		Short: "Show student guidance topics",
		Long: `Print built-in student guidance (English or Vietnamese).

With no topic, lists all topics. With a topic, prints that guide.
Language defaults to your project thesis.toml when run inside a
project, otherwise English; override with --lang.`,
		Example: `  ctu-thesis guide
  ctu-thesis guide figures
  ctu-thesis guide citations --lang vi`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			lang := o.lang
			if !cmd.Flags().Changed("lang") {
				if cfg, err := config.Load("thesis.toml"); err == nil {
					lang = cfg.Thesis.Language
				}
			}
			out := cmd.OutOrStdout()
			if len(args) == 0 {
				fmt.Fprint(out, "CTU Thesis guides — run: ctu-thesis guide <topic>\n\n")
				for _, t := range guide.Topics() {
					fmt.Fprintf(out, "  guide %s\n", t)
				}
				return nil
			}
			body, ok := guide.Render(args[0], lang)
			if !ok {
				return fmt.Errorf("%w: unknown guide topic %q (try: %s)", ErrUsage, args[0], strings.Join(guide.Topics(), ", "))
			}
			fmt.Fprintln(out, body)
			return nil
		},
	}
	cmd.Flags().StringVar(&o.lang, "lang", "en", "guide language: en or vi")
	root.AddCommand(cmd)
}
