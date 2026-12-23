package projector

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func isolateIgnoreConfig(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	return home
}

func TestMarkerScanAppliesScopedIgnoreRules(t *testing.T) {
	isolateIgnoreConfig(t)
	t.Setenv("PATH", t.TempDir())
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("/cache/\n!cache/keep.md\nbuild/**\n!build/keep.md\n*.old\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "sub", ".gitignore"), []byte("!keep.old\n/local.md\n"), 0o644)
	for _, path := range []string{
		"cache/keep.md", "sub/cache/keep.md", "build/keep.md", "build/drop.md",
		"sub/keep.old", "other/keep.old", "sub/local.md", "sub/deeper/local.md",
	} {
		writeTestFile(t, filepath.Join(root, path), []byte(markdownMarker+"\n"), 0o644)
	}
	want := []string{"build/keep.md", "sub/cache/keep.md", "sub/deeper/local.md", "sub/keep.old"}
	result, err := Init(root)
	if err != nil || !slices.Equal(result.Unmanaged, want) {
		t.Fatalf("init unmanaged = %v, %v, want %v", result.Unmanaged, err, want)
	}
	findings, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range findings {
		paths = append(paths, f.Path)
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("check = %v, want markers at %v", findings, want)
	}
}

func TestMarkerScanGlobalIgnores(t *testing.T) {
	for _, source := range []string{"configured", "xdg", "home"} {
		t.Run(source, func(t *testing.T) {
			home := isolateIgnoreConfig(t)
			var global string
			switch source {
			case "configured":
				if _, err := exec.LookPath("git"); err != nil {
					t.Skip("requires git config")
				}
				writeTestFile(t, filepath.Join(home, ".gitconfig"), []byte("[core]\nexcludesFile = ~/my-ignore\n"), 0o644)
				global = filepath.Join(home, "my-ignore")
			case "xdg":
				t.Setenv("PATH", t.TempDir())
				global = filepath.Join(home, "xdg", "git", "ignore")
			case "home":
				t.Setenv("PATH", t.TempDir())
				t.Setenv("XDG_CONFIG_HOME", "")
				global = filepath.Join(home, ".config", "git", "ignore")
			}
			writeTestFile(t, global, []byte("*.old\n"), 0o644)
			root := t.TempDir()
			writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("!keep.old\n"), 0o644)
			for _, name := range []string{"hidden.old", "keep.old"} {
				writeTestFile(t, filepath.Join(root, name), []byte(textMarker+"\n"), 0o644)
			}
			result, err := Render(root)
			if err != nil || !slices.Equal(result.Unmanaged, []string{"keep.old"}) {
				t.Fatalf("unmanaged = %v, %v", result.Unmanaged, err)
			}
		})
	}
}

func TestIgnoreRulesOnlyFilterMarkerDiscovery(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("*\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "hidden"), []byte(textMarker+"\n"), 0o644)
	if _, err := Render(root); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, ".awf", "VERSION"), []byte("stale"), 0o644)
	writeTestFile(t, filepath.Join(root, ".awf", "efforts", ".gitignore"), []byte(textMarker+"\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "docs", "invalid.md"), []byte("missing metadata"), 0o644)
	findings, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range findings {
		paths = append(paths, f.Path)
	}
	if !slices.Equal(paths, []string{".awf/VERSION", ".awf/efforts/.gitignore", "docs/invalid.md"}) {
		t.Fatalf("unexpected findings: %v", findings)
	}
	writeTestFile(t, filepath.Join(root, ".awf", "project.md"), nil, 0o644)
	if _, err := Render(root); err == nil || !strings.Contains(err.Error(), ".awf/project.md") {
		t.Fatalf("ignored legacy source: %v", err)
	}
}

func TestNonRegularGlobalIgnoreDoesNotDisableScan(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("requires git config")
	}
	home := isolateIgnoreConfig(t)
	writeTestFile(t, filepath.Join(home, ".gitconfig"), []byte("[core]\nexcludesFile = "+os.DevNull+"\n"), 0o644)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "old.md"), []byte(markdownMarker+"\n"), 0o644)
	result, err := Render(root)
	if err != nil || !slices.Equal(result.Unmanaged, []string{"old.md"}) {
		t.Fatalf("unmanaged = %v, %v", result.Unmanaged, err)
	}
}

func TestMarkerScanPrunesBeforeReadingRules(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, ".gitignore"), []byte("cache/\n"), 0o644)
	writeTestFile(t, filepath.Join(root, "nested", ".git"), []byte("gitdir: elsewhere"), 0o644)
	for _, dir := range []string{"cache", "nested", ".awf/efforts/private"} {
		writeTestFile(t, filepath.Join(root, dir, ".gitignore"), nil, 0)
	}
	if _, err := Render(root); err != nil {
		t.Fatalf("read excluded directory: %v", err)
	}
}

func TestUnreadableRulesAbortBeforeWrites(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	// A symlinked ignore file should be skipped without hiding a deeper read error.
	external := filepath.Join(t.TempDir(), "exclude")
	writeTestFile(t, external, []byte("*\n"), 0o644)
	if err := os.Symlink(external, filepath.Join(root, ".gitignore")); err != nil {
		t.Skip(err)
	}
	writeTestFile(t, filepath.Join(root, "old.md"), []byte(markdownMarker+"\n"), 0o644)
	result, err := Render(root)
	if err != nil || !slices.Equal(result.Unmanaged, []string{"old.md"}) {
		t.Fatalf("symlinked rules affected scan: %v, %v", result.Unmanaged, err)
	}
	blocked := filepath.Join(root, "sub", ".gitignore")
	writeTestFile(t, blocked, nil, 0)
	if _, err := os.ReadFile(blocked); !os.IsPermission(err) {
		t.Skip("requires permission enforcement")
	}
	version := filepath.Join(root, VersionPath)
	writeTestFile(t, version, []byte("stale"), 0o644)
	if _, err := Render(root); err == nil || !strings.Contains(err.Error(), blocked) {
		t.Fatalf("expected read error for %s, got %v", blocked, err)
	}
	if got, err := os.ReadFile(version); err != nil || string(got) != "stale" {
		t.Fatalf("version changed before scan succeeded: %q, %v", got, err)
	}
}
