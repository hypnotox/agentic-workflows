package projector

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedFilesRefuseLinkedParents(t *testing.T) {
	isolateIgnoreConfig(t)
	for _, directory := range []string{".awf", ".agents/skills", ".claude/skills/awf-topics"} {
		t.Run(directory, func(t *testing.T) {
			root := t.TempDir()
			if _, err := Init(root); err != nil {
				t.Fatal(err)
			}
			parent := filepath.Join(root, directory)
			outside := filepath.Join(t.TempDir(), "outside")
			if err := os.Rename(parent, outside); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, parent); err != nil {
				t.Fatal(err)
			}
			// Even byte-identical files outside the checkout must fail inspection.
			if _, err := Check(root); err == nil || !strings.Contains(err.Error(), directory) {
				t.Errorf("Check() error = %v, want linked directory %q", err, directory)
			}
			// This output sorts before .awf and .claude, so a late refusal
			// could refresh it before noticing the link.
			stale := filepath.Join(root, ".agents", "skills", "awf-adr", "SKILL.md")
			writeTestFile(t, stale, []byte(markdownMarker+"\nstale\n"), 0o644)
			if _, err := Render(root); err == nil || !strings.Contains(err.Error(), directory) {
				t.Errorf("Render() error = %v, want linked directory %q", err, directory)
			}
			if data, err := os.ReadFile(stale); err != nil || !strings.Contains(string(data), "stale") {
				t.Fatalf("preflight failed to preserve skill: %q, %v", data, err)
			}
		})
	}
}

func TestLinkedSourceDirectories(t *testing.T) {
	for _, directory := range []string{"docs", "docs/topics", ".awf/parts"} {
		t.Run(directory, func(t *testing.T) {
			root := t.TempDir()
			link := filepath.Join(root, directory)
			if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(t.TempDir(), link); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadTopics(root); err == nil || !strings.Contains(err.Error(), directory) {
				t.Errorf("LoadTopics() error = %v, want linked directory %q", err, directory)
			}
		})
	}
}

func TestRenderChecksRetiredMarkerParentsBeforeWriting(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".awf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(root, ".awf", "efforts")); err != nil {
		t.Fatal(err)
	}
	if _, err := Render(root); err == nil || !strings.Contains(err.Error(), ".awf/efforts") {
		t.Errorf("Render() error = %v, want linked efforts directory", err)
	}
	if _, err := os.Stat(filepath.Join(root, "awf")); !os.IsNotExist(err) {
		t.Errorf("Render wrote wrapper before checking retired markers: %v", err)
	}
}

func TestInitPreservesExternalVersion(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	version := filepath.Join(outside, "VERSION")
	writeTestFile(t, version, []byte("unrelated"), 0o644)
	if err := os.Symlink(outside, filepath.Join(root, ".awf")); err != nil {
		t.Fatal(err)
	}
	if _, err := Init(root); err == nil {
		t.Error("Init() accepted a linked .awf directory")
	}
	if data, err := os.ReadFile(version); err != nil || string(data) != "unrelated" {
		t.Errorf("external VERSION = %q, %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".agents")); !os.IsNotExist(err) {
		t.Errorf("Init() wrote skills before refusing linked .awf: %v", err)
	}
}
