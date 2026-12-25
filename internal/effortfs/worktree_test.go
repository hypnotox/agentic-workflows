package effortfs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func newGitRepository(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)

	root := t.TempDir()
	runGit(t, root, "init", "--quiet")
	runGit(t, root, "-c", "user.name=awf", "-c", "user.email=awf@example.invalid", "commit", "--quiet", "--allow-empty", "--message", "initial")
	return root
}

func TestAddWorktreeCreatesFlatSiblingCheckouts(t *testing.T) {
	root := newGitRepository(t)
	t.Setenv("GIT_TRACE", "1")
	primaryInfo, err := os.Stat(root)
	if err != nil {
		t.Fatal(err)
	}
	memoryRelative, err := New(root, "ship-it")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	worktreesRoot := filepath.Join(root, ".awf", "worktrees")
	for _, checkout := range []struct {
		suffix string
		name   string
		branch string
	}{
		{suffix: "", name: "ship-it.default", branch: "awf/ship-it/default"},
		{suffix: "tests", name: "ship-it.tests", branch: "awf/ship-it/tests"},
	} {
		worktree, err := AddWorktree(root, "ship-it", checkout.suffix)
		if err != nil {
			t.Fatalf("AddWorktree(%q) error = %v", checkout.suffix, err)
		}
		if want := filepath.Join(worktreesRoot, checkout.name); worktree.Path != want {
			t.Fatalf("AddWorktree(%q) path = %q, want %q", checkout.suffix, worktree.Path, want)
		}
		if worktree.Branch != checkout.branch {
			t.Fatalf("AddWorktree(%q) branch = %q, want %q", checkout.suffix, worktree.Branch, checkout.branch)
		}
		if want := filepath.Join(root, memoryRelative); worktree.MemoryPath != want {
			t.Fatalf("AddWorktree(%q) memory = %q, want %q", checkout.suffix, worktree.MemoryPath, want)
		}
		if _, err := os.Lstat(filepath.Join(worktree.Path, ".git")); err != nil {
			t.Fatalf("AddWorktree(%q) checkout: %v", checkout.suffix, err)
		}
		for _, caller := range []string{root, worktree.Path} {
			primary, err := Root(caller)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := os.Stat(primary); err != nil || !os.SameFile(got, primaryInfo) {
				t.Fatalf("Root(%q) = %q, want primary %q", caller, primary, root)
			}
		}

		if _, err := AddWorktree(root, "ship-it", checkout.suffix); err == nil {
			t.Fatalf("repeated AddWorktree(%q) error = nil, want collision", checkout.suffix)
		}
	}

	// Native removal must leave nothing behind for an effort.
	for _, name := range []string{"ship-it.default", "ship-it.tests"} {
		runGit(t, root, "worktree", "remove", filepath.Join(worktreesRoot, name))
	}
	entries, err := os.ReadDir(worktreesRoot)
	if err != nil {
		t.Fatalf("read worktrees directory: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("worktrees directory after removal has %d entries, want none", len(entries))
	}
}

func TestEffortRootWithoutGit(t *testing.T) {
	root := newGitRepository(t)
	t.Setenv("PATH", t.TempDir())
	if got, err := Root(root); err != nil || got != root {
		t.Fatalf("Root() = %q, %v, want local root", got, err)
	}
}

func TestEffortRootRetainsGitDiagnostic(t *testing.T) {
	root := newGitRepository(t)
	t.Setenv("GIT_DIR", filepath.Join(root, "missing-git-directory"))
	if _, err := Root(root); err == nil || !strings.Contains(err.Error(), "missing-git-directory") {
		t.Fatalf("missing Git diagnostic: %v", err)
	}
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	if _, err := git(root, args...); err != nil {
		t.Fatal(err)
	}
}

func TestAddWorktreeRefusesLinkedParentBeforeGit(t *testing.T) {
	root := newGitRepository(t)
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, ".awf", "worktrees")); err != nil {
		t.Fatal(err)
	}
	if _, err := AddWorktree(root, "active", ""); err == nil || !strings.Contains(err.Error(), ".awf/worktrees") {
		t.Errorf("AddWorktree() error = %v, want linked worktree directory", err)
	}
	if branches, err := git(root, "branch", "--list", "awf/*"); err != nil || len(branches) != 0 {
		t.Errorf("unexpected worktree branches %q, %v", branches, err)
	}
}

func TestAddWorktreeForMissingEffortNamesNextStep(t *testing.T) {
	_, err := AddWorktree(t.TempDir(), "missing", "")
	if err == nil {
		t.Fatal("AddWorktree for a missing effort succeeded")
	}
	for _, term := range []string{`"missing"`, "awf effort list", "awf new effort"} {
		if !strings.Contains(err.Error(), term) {
			t.Errorf("error %q lacks %q", err, term)
		}
	}
}
