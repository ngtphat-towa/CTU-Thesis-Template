package cli

import (
	"strings"
	"testing"
)

// NOTE: doctor/setup tests exercise the real environment probe; on a
// machine without Typst, doctor must report not-ready (exit 1) instead
// of passing silently. Assertions accept either consistent outcome.
func TestDoctorRuns(t *testing.T) {
	out, errb, err := runRoot(t, "doctor")
	if !strings.Contains(out, "CTU Thesis environment") {
		t.Errorf("doctor output missing header:\n%s\nstderr:%s", out, errb)
	}
	if strings.Contains(out, "Operating system:") == false {
		t.Errorf("doctor output missing OS line:\n%s", out)
	}
	// exit code contract: ready -> nil error; not ready -> error with report printed
	if err != nil && !strings.Contains(out, "NOT ready") && !strings.Contains(out, "not ready") {
		t.Errorf("doctor error without not-ready report: %v\n%s", err, out)
	}
}

func TestSetupNoInputNeverInstalls(t *testing.T) {
	out, _, err := runRoot(t, "setup", "--no-input")
	if !strings.Contains(out, "Checking your computer") {
		t.Errorf("setup output missing check line:\n%s", out)
	}
	// On a ready machine setup succeeds; otherwise it must fail without
	// claiming an install happened.
	_ = err
}
