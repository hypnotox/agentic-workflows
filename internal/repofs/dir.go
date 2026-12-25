// Package repofs validates repository paths and creates files without replacement.
package repofs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CheckDir rejects symlinks and other non-directory components below root.
// Missing directories are valid during preflight and are never created.
func CheckDir(root, relative string) error {
	return walkDir(root, relative, false)
}

// EnsureDir applies the same checks and creates missing directories.
func EnsureDir(root, relative string) error {
	return walkDir(root, relative, true)
}

func walkDir(root, relative string, create bool) error {
	if !filepath.IsLocal(relative) {
		return fmt.Errorf("expected a repository-relative directory, got %q", relative)
	}
	var prefix string
	for component := range strings.SplitSeq(filepath.Clean(relative), string(filepath.Separator)) {
		if component == "." {
			continue
		}
		prefix = filepath.Join(prefix, component)
		path := filepath.Join(root, prefix)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			if !create {
				return nil
			}
			if err := os.Mkdir(path, 0o755); err == nil {
				continue
			} else if !os.IsExist(err) {
				return fmt.Errorf("create %s: %w", filepath.ToSlash(prefix), err)
			}
			info, err = os.Lstat(path)
		}
		if err != nil {
			return fmt.Errorf("inspect %s: %w", filepath.ToSlash(prefix), err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s is not a directory (symbolic link)", filepath.ToSlash(prefix))
		}
		if !info.IsDir() {
			return fmt.Errorf("%s is not a directory", filepath.ToSlash(prefix))
		}
	}
	return nil
}
