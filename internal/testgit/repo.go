// Package testgit provides isolated Git repositories for AWF tests.
package testgit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// New returns a temporary checkout with one commit. Keep Git isolated for
// the whole test, including commands run by AWF inside linked checkouts.
func New(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires Git")
	}
	// Hooks can export repository, index and object paths that override Dir.
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "GIT_") {
			continue
		}
		key, _, _ := strings.Cut(entry, "=")
		t.Setenv(key, "") // Register restoration before unsetting the key.
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init", "--quiet", "--template="},
		{"-c", "user.name=awf", "-c", "user.email=awf@example.invalid", "commit", "--allow-empty", "-m", "initial"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v, %s", args, err, output)
		}
	}
	return root
}
