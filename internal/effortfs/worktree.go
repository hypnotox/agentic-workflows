package effortfs

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/hypnotox/agentic-workflows/internal/repofs"
)

// Root finds the main Git checkout for shared effort memory. Commands run from
// a checkout root; without Git or a .git entry, memory stays local to that root.
func Root(root string) (string, error) {
	if exists, err := pathExists(filepath.Join(root, ".git")); err != nil {
		return "", err
	} else if !exists {
		return root, nil
	}

	output, err := git(root, ".git", "worktree", "list", "--porcelain", "-z")
	if errors.Is(err, exec.ErrNotFound) {
		return root, nil
	}
	if err != nil {
		return "", err
	}
	first, _, _ := bytes.Cut(output, []byte{0})
	primary, ok := bytes.CutPrefix(first, []byte("worktree "))
	if !ok || len(primary) == 0 {
		return "", fmt.Errorf("git worktree list did not report a main checkout")
	}
	return string(primary), nil
}

// Worktree describes a newly created checkout and its coordinating memory.
type Worktree struct {
	Path       string
	Branch     string
	MemoryPath string
}

// AddWorktree creates a sibling checkout from the primary checkout's HEAD.
// An empty suffix selects the default checkout; explicit suffixes cannot be default.
func AddWorktree(primary, slug, suffix string) (Worktree, error) {
	if err := validateSlug(slug); err != nil {
		return Worktree{}, err
	}
	component := "default"
	if suffix != "" {
		if suffix == component {
			return Worktree{}, fmt.Errorf("worktree suffix %q is reserved; omit --suffix for the default checkout", suffix)
		}
		if err := repofs.ValidateSlug("worktree suffix", suffix); err != nil {
			return Worktree{}, err
		}
		component = suffix
	}

	memoryRelative, err := activeMemory(primary, slug)
	if err != nil {
		return Worktree{}, err
	}
	gitDir := ".git"
	if exists, err := pathExists(filepath.Join(primary, gitDir)); err != nil {
		return Worktree{}, err
	} else if !exists {
		// With a separate Git directory, worktree list can report that
		// directory itself as primary. Validate it without searching parents.
		gitDir = "."
		if _, err := git(primary, gitDir, "rev-parse", "--resolve-git-dir", "."); err != nil {
			return Worktree{}, fmt.Errorf("%w\nRun this command from the Git checkout root", err)
		}
	}

	// A dot cannot appear in a slug or suffix, so flat names never collide across efforts.
	worktrees := filepath.Join(".awf", "worktrees")
	if err := repofs.CheckDir(primary, worktrees); err != nil {
		return Worktree{}, err
	}
	const inspect = "In the selected checkout, clear Git location overrides such as GIT_DIR and run `git worktree list`"
	path := filepath.Join(primary, worktrees, slug+"."+component)
	if exists, err := pathExists(path); err != nil {
		return Worktree{}, fmt.Errorf("inspect worktree destination: %w", err)
	} else if exists {
		return Worktree{}, fmt.Errorf("worktree destination %q already exists. %s. Use --suffix <suffix> for another destination", path, inspect)
	}
	branch := "awf/" + slug + "/" + component
	if _, err := git(primary, gitDir, "worktree", "add", "-b", branch, path, "HEAD"); err != nil {
		if _, exited := errors.AsType[*exec.ExitError](err); exited {
			err = fmt.Errorf("%w\nGit may have created the worktree or branch. %s and `git branch --list %s` before retrying", err, inspect, branch)
		}
		return Worktree{}, err
	}
	return Worktree{Path: path, Branch: branch, MemoryPath: filepath.Join(primary, memoryRelative)}, nil
}

func git(root, gitDir string, args ...string) ([]byte, error) {
	command := exec.Command("git", args...)
	if command.Err != nil {
		return nil, fmt.Errorf("%w. Check that Git is installed and on PATH", command.Err)
	}
	command.Dir = root
	// Hooks can export paths from another checkout. Pin Git to this
	// directory so it can never discover a parent repository.
	for _, entry := range command.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_COMMON_DIR", "GIT_INDEX_FILE",
			"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_SHALLOW_FILE", "GIT_GRAFT_FILE":
			continue
		}
		command.Env = append(command.Env, entry)
	}
	command.Env = append(command.Env, "GIT_DIR="+gitDir)

	// Porcelain records must stay separate from diagnostics such as GIT_TRACE.
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s in %q: %w: %s", strings.Join(args, " "), root, err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}
