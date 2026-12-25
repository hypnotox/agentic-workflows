package effortfs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hypnotox/agentic-workflows/internal/testgit"
)

func TestAddWorktreeCreatesFlatSiblingCheckouts(t *testing.T) {
	root := testgit.New(t)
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

func TestEffortRootIgnoresOtherRepository(t *testing.T) {
	root := testgit.New(t)
	other := testgit.New(t)
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	t.Setenv("GIT_COMMON_DIR", filepath.Join(other, ".git"))
	if got, err := Root(root); err != nil || got != root {
		t.Fatalf("Root(%q) = %q, %v, want selected checkout", root, got, err)
	}
}

func TestAddWorktreeUsesPrimaryHEADDespiteLinkedGitDir(t *testing.T) {
	root := testgit.New(t)
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	linked, err := AddWorktree(root, "active", "")
	if err != nil {
		t.Fatal(err)
	}
	runGit(t, linked.Path, "-c", "user.name=awf", "-c", "user.email=awf@example.invalid", "commit", "--allow-empty", "-m", "linked")
	want, err := git(root, ".git", "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("GIT_DIR", filepath.Join(linked.Path, ".git"))
	primary, err := Root(linked.Path)
	if err != nil {
		t.Fatal(err)
	}
	sibling, err := AddWorktree(primary, "active", "tests")
	if err != nil {
		t.Fatal(err)
	}
	if got, err := git(root, ".git", "rev-parse", sibling.Branch); err != nil || string(got) != string(want) {
		t.Fatalf("%s points to %q, %v, want primary HEAD %q", sibling.Branch, got, err, want)
	}
}

func TestAddWorktreeWithSeparateGitDir(t *testing.T) {
	root := testgit.New(t)
	admin := filepath.Join(root, "admin")
	runGit(t, root, "init", "--separate-git-dir="+admin)
	primary, err := Root(root)
	if err != nil || primary != admin {
		t.Fatalf("Root(%q) = %q, %v, want Git's primary %q", root, primary, err, admin)
	}
	memory, err := New(primary, "active")
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := AddWorktree(primary, "active", "")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(admin, ".awf", "worktrees", "active.default"); worktree.Path != want {
		t.Fatalf("worktree path = %q, want %q", worktree.Path, want)
	}
	if branch, err := git(worktree.Path, ".git", "branch", "--show-current"); err != nil || strings.TrimSpace(string(branch)) != "awf/active/default" {
		t.Fatalf("worktree branch = %q, %v", branch, err)
	}
	if got, err := Root(worktree.Path); err != nil || got != admin || worktree.MemoryPath != filepath.Join(got, memory) {
		t.Fatalf("worktree root = %q, %v, shared memory = %q", got, err, worktree.MemoryPath)
	}
}

func TestAddWorktreeRefusesParentRepository(t *testing.T) {
	parent := testgit.New(t)
	root := filepath.Join(parent, "nested")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, err := Root(root); err != nil || got != root {
		t.Fatalf("Root() = %q, %v, want local root", got, err)
	}
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddWorktree(root, "active", ""); err == nil || !strings.Contains(err.Error(), "checkout root") {
		t.Errorf("AddWorktree() error = %v, want checkout root guidance", err)
	}
	if branches, err := git(parent, ".git", "branch", "--list", "awf/*"); err != nil || len(branches) != 0 {
		t.Errorf("unexpected worktree branches %q, %v", branches, err)
	}
}

func TestAddWorktreeReportsHookFailureAndRecovery(t *testing.T) {
	root := testgit.New(t)
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	hooks := t.TempDir()
	runGit(t, root, "config", "core.hooksPath", hooks)
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte("#!/bin/sh\necho checkout-hook-failed >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := AddWorktree(root, "active", "")
	if err == nil {
		t.Fatal("AddWorktree succeeded despite failing hook")
	}
	for _, term := range []string{"checkout-hook-failed", "selected checkout", "GIT_DIR", "git worktree list", "git branch --list awf/active/default"} {
		if !strings.Contains(err.Error(), term) {
			t.Errorf("error %q lacks %q", err, term)
		}
	}
	if list, err := git(root, ".git", "worktree", "list", "--porcelain"); err != nil || !strings.Contains(string(list), "branch refs/heads/awf/active/default") {
		t.Fatalf("expected a registered worktree after hook failure, got %q, %v", list, err)
	}
}

func TestAddWorktreeRefusesOccupiedFile(t *testing.T) {
	root := testgit.New(t)
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, ".awf", "worktrees")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "active.default")
	if err := os.WriteFile(path, []byte("occupied"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := AddWorktree(root, "active", "")
	if err == nil {
		t.Fatal("AddWorktree accepted an occupied destination")
	}
	for _, term := range []string{path, "selected checkout", "GIT_DIR", "git worktree list"} {
		if !strings.Contains(err.Error(), term) {
			t.Errorf("error %q lacks %q", err, term)
		}
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "occupied" {
		t.Fatalf("destination after collision = %q, %v", data, err)
	}
}

func TestEffortRootWithoutGit(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if got, err := Root(root); err != nil || got != root {
		t.Fatalf("Root() = %q, %v, want local root", got, err)
	}
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	_, err := AddWorktree(root, "active", "")
	if err == nil || !strings.Contains(err.Error(), "installed") || strings.Contains(err.Error(), "git worktree list") {
		t.Fatalf("AddWorktree() error = %v, want Git installation guidance without partial-creation warning", err)
	}
}

func TestEffortRootRetainsGitDiagnostic(t *testing.T) {
	root := filepath.Join(testgit.New(t), "broken")
	if err := os.Mkdir(root, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: missing-git-directory\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Root(root); err == nil || !strings.Contains(err.Error(), ".git") {
		t.Fatalf("missing Git diagnostic: %v", err)
	}
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	if _, err := git(root, ".git", args...); err != nil {
		t.Fatal(err)
	}
}

func TestAddWorktreeRefusesLinkedParentBeforeGit(t *testing.T) {
	root := testgit.New(t)
	if _, err := New(root, "active"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, ".awf", "worktrees")); err != nil {
		t.Fatal(err)
	}
	if _, err := AddWorktree(root, "active", ""); err == nil || !strings.Contains(err.Error(), ".awf/worktrees") {
		t.Errorf("AddWorktree() error = %v, want linked worktree directory", err)
	}
	if branches, err := git(root, ".git", "branch", "--list", "awf/*"); err != nil || len(branches) != 0 {
		t.Errorf("unexpected worktree branches %q, %v", branches, err)
	}
}

func TestAddWorktreeIdentifiesInvalidSuffix(t *testing.T) {
	_, err := AddWorktree(t.TempDir(), "active", "_bad")
	if err == nil || !strings.Contains(err.Error(), "worktree suffix") || strings.Contains(err.Error(), "effort slug") {
		t.Fatalf("AddWorktree() error = %v, want invalid suffix only", err)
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
