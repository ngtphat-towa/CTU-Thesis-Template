package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestAcquireLockRefusesRunningPreview(t *testing.T) {
	dir := t.TempDir()
	lock := filepath.Join(dir, ".ctu-thesis", "preview.lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		t.Fatal(err)
	}
	// Lock held by a live pid (this test process) must be refused.
	if err := os.WriteFile(lock, []byte(strconv.Itoa(os.Getpid())+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := acquireLock(lock)
	if err == nil || !strings.Contains(err.Error(), "already running") {
		t.Errorf("expected already-running refusal, got %v", err)
	}
}

func TestAcquireLockReplacesStaleLock(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("pidAlive is conservative on Windows (no signal 0); stale-lock replacement not tested there")
	}
	dir := t.TempDir()
	lock := filepath.Join(dir, ".ctu-thesis", "preview.lock")
	if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
		t.Fatal(err)
	}
	// Extremely likely-dead pid → stale lock replaced with ours.
	if err := os.WriteFile(lock, []byte("999999\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := acquireLock(lock); err != nil {
		t.Fatalf("stale lock should be replaced: %v", err)
	}
	b, _ := os.ReadFile(lock)
	if strings.TrimSpace(string(b)) != strconv.Itoa(os.Getpid()) {
		t.Errorf("lock not updated to current pid: %q", b)
	}
}
