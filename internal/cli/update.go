package cli

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"github.com/phatngth-dev/CTU-Thesis-Template/internal/update"
	"github.com/phatngth-dev/CTU-Thesis-Template/internal/version"
)

// updaterFactory builds the release updater (overridable in tests).
var updaterFactory func() *update.Updater

// executablePath locates the current binary (overridable in tests).
var executablePath = os.Executable

func makeUpdater() *update.Updater {
	if updaterFactory != nil {
		return updaterFactory()
	}
	return update.New(runtime.GOOS, runtime.GOARCH)
}

type updateOpts struct {
	check   bool
	version string
	force   bool
	noInput bool
}

func init() { registerCmd(newUpdateCmd) }

func newUpdateCmd(root *cobra.Command) {
	var o updateOpts
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for and install a newer (or chosen older) release",
		Long: `Check GitHub Releases for a newer ctu-thesis version and, after
confirmation, download, checksum-verify, and install it over the
current executable.

  ctu-thesis update                 update to the latest release
  ctu-thesis update --check         only report availability
  ctu-thesis update --version 0.1.0 install a specific version (downgrade allowed)
  ctu-thesis update --force         reinstall the current version

With --no-input, no confirmation is asked. A failed download or checksum
leaves the current binary untouched.`,
		Example: `  ctu-thesis update --check
  ctu-thesis update --no-input`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUpdate(cmd, &o)
		},
	}
	cmd.Flags().BoolVar(&o.check, "check", false, "only check whether an update is available")
	cmd.Flags().StringVar(&o.version, "version", "", "install this specific version instead of latest (downgrade allowed)")
	cmd.Flags().BoolVar(&o.force, "force", false, "reinstall even if already at the target version")
	cmd.Flags().BoolVar(&o.noInput, "no-input", false, "do not ask for confirmation")
	root.AddCommand(cmd)
}

func runUpdate(cmd *cobra.Command, o *updateOpts) error {
	out := cmd.OutOrStdout()
	u := makeUpdater()
	ctx := context.Background()
	current := version.CLI

	target := strings.TrimPrefix(o.version, "v")
	if target == "" {
		latest, err := u.Latest(ctx)
		if err != nil {
			return err
		}
		target = latest
	}
	rel := update.Relation(current, target)
	fmt.Fprintf(out, "Current version: %s\nTarget version:  %s\n", current, target)

	if o.check {
		switch rel {
		case "update":
			fmt.Fprintln(out, "Update available. Run: ctu-thesis update")
		case "downgrade":
			fmt.Fprintln(out, "Target is older than the installed version (downgrade).")
		default:
			fmt.Fprintln(out, "You are using the latest version.")
		}
		return nil
	}
	if rel == "same" && !o.force {
		fmt.Fprintf(out, "Already at version %s (use --force to reinstall).\n", target)
		return nil
	}
	if rel == "downgrade" {
		fmt.Fprintln(out, "Warning: this is a downgrade to an older release.")
	}
	if interactive(o.noInput) {
		var confirm bool
		verb := "Update"
		if rel == "downgrade" {
			verb = "Downgrade"
		}
		err := huh.NewConfirm().
			Title(fmt.Sprintf("%s ctu-thesis from %s to %s?", verb, current, target)).
			Value(&confirm).Run()
		if err != nil {
			return err
		}
		if !confirm {
			fmt.Fprintln(out, "Update cancelled; nothing was changed.")
			return ErrSilent
		}
	}
	exe, err := executablePath()
	if err != nil {
		return fmt.Errorf("locate current executable: %w", err)
	}
	fmt.Fprintln(out, "Downloading and verifying release...")
	if err := u.Install(ctx, target, exe); err != nil {
		return err
	}
	fmt.Fprintf(out, "[OK] Updated ctu-thesis %s -> %s\n", current, target)
	return nil
}
