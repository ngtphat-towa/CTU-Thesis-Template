package cli

import (
	"bytes"
	"strings"
	"testing"
)

func runRoot(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	root := NewRootCmd()
	var out, errb bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errb)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), errb.String(), err
}

func TestRootHelpAndVersion(t *testing.T) {
	out, _, err := runRoot(t, "--help")
	if err != nil {
		t.Fatalf("--help error: %v", err)
	}
	if !strings.Contains(out, "ctu-thesis") || !strings.Contains(out, "version") {
		t.Errorf("help missing expected content:\n%s", out)
	}

	out, _, err = runRoot(t, "version")
	if err != nil {
		t.Fatalf("version error: %v", err)
	}
	for _, want := range []string{"CLI", "template version", "config schema", "academic ruleset"} {
		if !strings.Contains(out, want) {
			t.Errorf("version output missing %q:\n%s", want, out)
		}
	}
}

func TestExitCodeContract(t *testing.T) {
	if ExitCode(nil) != 0 {
		t.Error("nil error must map to 0")
	}
	if ExitCode(ErrUsage) != 2 {
		t.Error("ErrUsage must map to 2")
	}
	_, errb, err := runRoot(t, "--bogus-flag")
	if ExitCode(err) != 2 {
		t.Errorf("unknown flag must map to exit 2, got err=%v", err)
	}
	if !strings.Contains(errb, "[USAGE]") {
		t.Errorf("unknown flag must print [USAGE] to stderr, got %q", errb)
	}
}
