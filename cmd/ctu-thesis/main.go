// Command ctu-thesis is the CTU Thesis CLI entry point.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/cli"
)

func main() {
	root := cli.NewRootCmd()
	if err := root.Execute(); err != nil {
		if !errors.Is(err, cli.ErrUsage) && !errors.Is(err, cli.ErrSilent) {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(cli.ExitCode(err))
	}
}
