// Package effortfs manages filesystem-resident effort memory beneath a repository root.
package effortfs

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/hypnotox/agentic-workflows/internal/repofs"
)

//go:embed templates/memory.md
var memoryTemplateSource string

var memoryTemplate = template.Must(template.New("memory").Parse(memoryTemplateSource))

const memoryName = "memory.md"

// Memory is a compact snapshot; past either limit it is due for compaction.
const (
	MemoryLineLimit = 60
	MemoryByteLimit = 6000
)

// MemorySize returns a memory body's line and byte counts and whether either
// exceeds its limit. It measures size only; the contents stay opaque.
func MemorySize(body []byte) (lines, size int, oversized bool) {
	lines = bytes.Count(body, []byte{'\n'})
	if len(body) > 0 && body[len(body)-1] != '\n' {
		lines++
	}
	size = len(body)
	return lines, size, lines > MemoryLineLimit || size > MemoryByteLimit
}

// New creates a new active effort and returns the repository-relative path to
// its memory file.
func New(root, slug string) (string, error) {
	if err := validateSlug(slug); err != nil {
		return "", err
	}

	activeRelative := activePath(slug)
	archiveRelative := archivePath(slug)
	if err := checkEffortDirs(root); err != nil {
		return "", err
	}
	if exists, err := pathExists(filepath.Join(root, activeRelative)); err != nil {
		return "", fmt.Errorf("check active effort %q: %w", slug, err)
	} else if exists {
		return "", fmt.Errorf("effort path %s already exists. Run `awf effort list` to see active efforts or choose another slug", filepath.ToSlash(activeRelative))
	}
	if exists, err := pathExists(filepath.Join(root, archiveRelative)); err != nil {
		return "", fmt.Errorf("check archived effort %q: %w", slug, err)
	} else if exists {
		return "", fmt.Errorf("archived effort %q already exists at %s. Choose another slug", slug, filepath.ToSlash(archiveRelative))
	}

	var body strings.Builder
	if err := memoryTemplate.Execute(&body, slug); err != nil {
		return "", fmt.Errorf("render memory for effort %q: %w", slug, err)
	}
	activeDirectory := filepath.Join(root, activeRelative)
	if err := repofs.EnsureDir(root, activeRoot()); err != nil {
		return "", fmt.Errorf("create active efforts directory: %w", err)
	}
	if err := os.Mkdir(activeDirectory, 0o755); err != nil {
		return "", fmt.Errorf("create active effort %q: %w", slug, err)
	}

	memoryRelative := filepath.Join(activeRelative, memoryName)
	if err := repofs.CreateFile(filepath.Join(root, memoryRelative), body.String()); err != nil {
		return "", errors.Join(fmt.Errorf("create memory for effort %q: %w", slug, err), os.Remove(activeDirectory))
	}
	return memoryRelative, nil
}

// List returns the sorted slugs of active efforts. An active effort is a
// directory containing a regular memory.md file.
func List(root string) ([]string, error) {
	if err := repofs.CheckDir(root, activeRoot()); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(filepath.Join(root, activeRoot()))
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("list active efforts: %w", err)
	}

	slugs := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || validateSlug(entry.Name()) != nil {
			continue
		}
		path, err := findMemory(root, entry.Name())
		if err != nil {
			return nil, err
		}
		if path != "" {
			slugs = append(slugs, entry.Name())
		}
	}
	return slugs, nil
}

// Show returns the repository-relative memory path and the memory file's raw
// contents.
func Show(root, slug string) (string, []byte, error) {
	if err := validateSlug(slug); err != nil {
		return "", nil, err
	}

	memoryRelative, err := activeMemory(root, slug)
	if err != nil {
		return "", nil, err
	}
	body, err := os.ReadFile(filepath.Join(root, memoryRelative))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil, missingEffort(root, slug)
		}
		return "", nil, fmt.Errorf("read memory for effort %q: %w", slug, err)
	}
	return memoryRelative, body, nil
}

func activeMemory(root, slug string) (string, error) {
	if err := repofs.CheckDir(root, activePath(slug)); err != nil {
		return "", err
	}
	path, err := findMemory(root, slug)
	if err != nil || path != "" {
		return path, err
	}
	exists, err := pathExists(filepath.Join(root, activePath(slug)))
	if err != nil {
		return "", fmt.Errorf("inspect active effort %q: %w", slug, err)
	}
	if !exists {
		return "", missingEffort(root, slug)
	}
	return "", fmt.Errorf("%s requires a regular memory.md file to be an active effort", filepath.ToSlash(activePath(slug)))
}

// findMemory returns an empty path for inactive directories. Callers have
// checked the slug and directory before inspecting the final component.
func findMemory(root, slug string) (string, error) {
	relative := filepath.Join(activePath(slug), memoryName)
	info, err := os.Lstat(filepath.Join(root, relative))
	if os.IsNotExist(err) || (err == nil && !info.Mode().IsRegular()) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("inspect active effort %q memory: %w", slug, err)
	}
	return relative, nil
}

// Finish moves an active effort directory into the archive and returns the
// repository-relative archive path.
func Finish(root, slug string) (string, error) {
	if err := validateSlug(slug); err != nil {
		return "", err
	}

	if _, err := activeMemory(root, slug); err != nil {
		return "", err
	}
	if err := repofs.CheckDir(root, archiveRoot()); err != nil {
		return "", err
	}
	activeDirectory := filepath.Join(root, activePath(slug))
	archiveRelative := archivePath(slug)
	archiveDirectory := filepath.Join(root, archiveRelative)
	if exists, err := pathExists(archiveDirectory); err != nil {
		return "", fmt.Errorf("check archived effort %q: %w", slug, err)
	} else if exists {
		return "", fmt.Errorf("archived effort %q already exists at %s; move that archive aside before finishing", slug, filepath.ToSlash(archiveRelative))
	}
	if err := repofs.EnsureDir(root, archiveRoot()); err != nil {
		return "", fmt.Errorf("create effort archive directory: %w", err)
	}
	if err := os.Rename(activeDirectory, archiveDirectory); err != nil {
		return "", fmt.Errorf("archive effort %q: %w", slug, err)
	}
	return archiveRelative, nil
}

func missingEffort(root, slug string) error {
	archive := archivePath(slug)
	if err := repofs.CheckDir(root, archive); err != nil {
		return err
	}
	if exists, err := pathExists(filepath.Join(root, archive)); err != nil {
		return fmt.Errorf("check archived effort %q: %w", slug, err)
	} else if exists {
		return fmt.Errorf("effort %q is archived at %s. Run `awf effort list` to see active efforts", slug, filepath.ToSlash(archive))
	}
	return fmt.Errorf("active effort %q does not exist; run `awf effort list` to see active efforts or `awf new effort %s` to create it", slug, slug)
}

func validateSlug(slug string) error {
	return repofs.ValidateSlug("effort slug", slug)
}

func checkEffortDirs(root string) error {
	if err := repofs.CheckDir(root, activeRoot()); err != nil {
		return err
	}
	return repofs.CheckDir(root, archiveRoot())
}

func activeRoot() string {
	return filepath.Join(".awf", "efforts")
}

func activePath(slug string) string {
	return filepath.Join(activeRoot(), slug)
}

func archiveRoot() string {
	return filepath.Join(".awf", "effort-archive")
}

func archivePath(slug string) string {
	return filepath.Join(archiveRoot(), slug)
}

func pathExists(path string) (bool, error) {
	_, err := os.Lstat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
