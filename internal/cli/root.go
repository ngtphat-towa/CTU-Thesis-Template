// Package cli wires Cobra commands to the internal services.
// Presentation only: commands parse flags, call services, render results.
package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

// ErrUsage marks errors that map to exit code 2 (usage error).
var ErrUsage = errors.New("usage")

// ErrSilent marks errors already fully reported to the user (exit 1,
// no extra "Error:" line from main).
var ErrSilent = errors.New("silent failure")

// ExitCode maps an Execute() error to the process exit code contract:
// 0 success, 1 operational failure, 2 usage error.
func ExitCode(err error) int {
	switch {
	case err == nil:
		return 0
	case errors.Is(err, ErrUsage):
		return 2
	case errors.Is(err, ErrSilent):
		return 1
	default:
		return 1
	}
}

var extraCmds []func(*cobra.Command)

// registerCmd lets each command file attach itself via init().
func registerCmd(fn func(*cobra.Command)) { extraCmds = append(extraCmds, fn) }

// NewRootCmd builds the ctu-thesis command tree.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "ctu-thesis",
		Short: "CTU Thesis — create, configure, validate and build your thesis",
		Long: `CTU Thesis CLI helps you create and complete a Can Tho University
graduation thesis without learning Typst or compilation commands.

Start with:  ctu-thesis new my-thesis`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		fmt.Fprintf(cmd.ErrOrStderr(), "[USAGE] %v\nRun '%s --help' for usage.\n", err, cmd.CommandPath())
		return fmt.Errorf("%w: %v", ErrUsage, err)
	})
	root.AddCommand(newVersionCmd())
	for _, fn := range extraCmds {
		fn(root)
	}
	return root
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Show CLI, template, schema and ruleset versions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprint(cmd.OutOrStdout(), versionText())
			return err
		},
	}
}
