package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/document"
	"github.com/ngtphat-towa/CTU-Thesis-Template/internal/environment"
)

type previewOpts struct {
	dir    string
	output string
}

func init() { registerCmd(newPreviewCmd) }

func newPreviewCmd(root *cobra.Command) {
	var o previewOpts
	cmd := &cobra.Command{
		Use:   "preview",
		Short: "Live-preview the thesis (recompiles on every save)",
		Long: `Start Typst watch mode for this project: the PDF rebuilds on every
save. Press Ctrl-C to stop. Only one preview may run per project.`,
		Example: `  ctu-thesis preview`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runPreview(cmd, o)
		},
	}
	cmd.Flags().StringVar(&o.dir, "dir", ".", "project directory")
	cmd.Flags().StringVar(&o.output, "output", "", "output PDF path (default: output/thesis.pdf)")
	root.AddCommand(cmd)
}

func runPreview(cmd *cobra.Command, o previewOpts) error {
	deps := environment.DefaultDeps()
	typst := deps.FindTypst()
	if typst == "" {
		return fmt.Errorf("Typst not found. Run 'ctu-thesis setup' or: %s", environment.ManualInstructions(deps.GOOS))
	}
	if _, err := os.Stat(filepath.Join(o.dir, "main.typ")); err != nil {
		return fmt.Errorf("main.typ not found in %s (run 'ctu-thesis init' first)", o.dir)
	}
	lockPath := filepath.Join(o.dir, ".ctu-thesis", "preview.lock")
	if err := acquireLock(lockPath); err != nil {
		return err
	}
	defer os.Remove(lockPath)

	out := document.ResolveOutput(document.BuildOptions{Dir: o.dir, Output: o.output})
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	c := exec.CommandContext(ctx, typst, "watch", "main.typ", out)
	c.Dir = o.dir
	c.Stdin = cmd.InOrStdin()
	c.Stdout = cmd.OutOrStdout()
	c.Stderr = cmd.ErrOrStderr()
	fmt.Fprintf(cmd.OutOrStdout(), "Previewing %s — recompiling on save. Ctrl-C to stop.\n", out)
	if err := c.Run(); err != nil && ctx.Err() == nil {
		return fmt.Errorf("preview stopped: %w", err)
	}
	return nil
}

func acquireLock(lockPath string) error {
	if b, err := os.ReadFile(lockPath); err == nil {
		pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
		if pid > 0 && pidAlive(pid) {
			return fmt.Errorf("a preview is already running for this project (pid %d); stop it first", pid)
		}
		_ = os.Remove(lockPath) // stale lock
	}
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(lockPath, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o644)
}

func pidAlive(pid int) bool {
	if runtime.GOOS == "windows" {
		return true // conservative: refuse when lock exists
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return p.Signal(syscall.Signal(0)) == nil
}
