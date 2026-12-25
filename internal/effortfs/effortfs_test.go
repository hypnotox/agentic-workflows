package effortfs

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	gotEmpty, err := List(root)
	if err != nil {
		t.Fatalf("List() before New() error = %v", err)
	}
	if len(gotEmpty) != 0 {
		t.Fatalf("List() before New() = %v, want empty", gotEmpty)
	}

	memoryPath, err := New(root, "ship-it")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	wantMemoryPath := filepath.Join(".awf", "efforts", "ship-it", "memory.md")
	if memoryPath != wantMemoryPath {
		t.Fatalf("New() path = %q, want %q", memoryPath, wantMemoryPath)
	}

	showPath, body, err := Show(root, "ship-it")
	if err != nil {
		t.Fatalf("Show() error = %v", err)
	}
	if showPath != wantMemoryPath {
		t.Fatalf("Show() path = %q, want %q", showPath, wantMemoryPath)
	}
	if len(body) == 0 {
		t.Fatal("Show() returned an empty starter")
	}
	initialBody := append([]byte(nil), body...)

	slugs, err := List(root)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if !reflect.DeepEqual(slugs, []string{"ship-it"}) {
		t.Fatalf("List() = %v, want [ship-it]", slugs)
	}

	archivePath, err := Finish(root, "ship-it")
	if err != nil {
		t.Fatalf("Finish() error = %v", err)
	}
	wantArchivePath := filepath.Join(".awf", "effort-archive", "ship-it")
	if archivePath != wantArchivePath {
		t.Fatalf("Finish() path = %q, want %q", archivePath, wantArchivePath)
	}
	if _, err := os.Stat(filepath.Join(root, wantMemoryPath)); !os.IsNotExist(err) {
		t.Fatalf("active memory after Finish() Stat error = %v, want not exist", err)
	}
	archivedBody, err := os.ReadFile(filepath.Join(root, wantArchivePath, "memory.md"))
	if err != nil {
		t.Fatalf("read archived memory: %v", err)
	}
	if !bytes.Equal(archivedBody, initialBody) {
		t.Fatalf("archived body = %q, want original %q", archivedBody, initialBody)
	}
}

func TestArchivedEffortReportsLocationInsteadOfSuggestingCreation(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if _, err := New(root, "done"); err != nil {
		t.Fatal(err)
	}
	archive, err := Finish(root, "done")
	if err != nil {
		t.Fatal(err)
	}
	_, _, showErr := Show(root, "done")
	_, finishErr := Finish(root, "done")
	_, worktreeErr := AddWorktree(root, "done", "")
	for _, err := range []error{showErr, finishErr, worktreeErr} {
		if err == nil || !strings.Contains(err.Error(), filepath.ToSlash(archive)) || strings.Contains(err.Error(), "awf new effort") {
			t.Errorf("expected archive location without creation advice, got %v", err)
		}
	}
}

func TestListReturnsSortedEffortsAndIgnoresUnrelatedEntries(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for _, slug := range []string{"zeta", "alpha", "middle"} {
		if _, err := New(root, slug); err != nil {
			t.Fatalf("New(%q) error = %v", slug, err)
		}
	}

	activeRoot := filepath.Join(root, ".awf", "efforts")
	if err := os.WriteFile(filepath.Join(activeRoot, "plain-file"), []byte("unrelated"), 0o644); err != nil {
		t.Fatalf("write unrelated file: %v", err)
	}
	if err := os.Mkdir(filepath.Join(activeRoot, "no-memory"), 0o755); err != nil {
		t.Fatalf("create unrelated directory: %v", err)
	}
	memoryDirectory := filepath.Join(activeRoot, "non-regular-memory", "memory.md")
	if err := os.MkdirAll(memoryDirectory, 0o755); err != nil {
		t.Fatalf("create non-regular memory entry: %v", err)
	}

	got, err := List(root)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	want := []string{"alpha", "middle", "zeta"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("List() = %v, want %v", got, want)
	}
}

func TestInactiveDirectoriesStayInPlace(t *testing.T) {
	for _, name := range []string{"missing", "directory", "linked", "bad.slug"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, ".awf", "efforts", name)
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			extra := filepath.Join(dir, "notes.md")
			if err := os.WriteFile(extra, []byte("keep"), 0o644); err != nil {
				t.Fatal(err)
			}
			memory := filepath.Join(dir, "memory.md")
			var err error
			switch name {
			case "directory":
				err = os.Mkdir(memory, 0o755)
			case "linked":
				err = os.Symlink(extra, memory)
			case "bad.slug":
				err = os.WriteFile(memory, []byte("memory"), 0o644)
			}
			if err != nil {
				t.Fatal(err)
			}
			if slugs, err := List(root); err != nil || len(slugs) != 0 {
				t.Errorf("List() = %v, %v", slugs, err)
			}
			if _, err := New(root, name); err == nil || strings.Contains(err.Error(), "awf effort show") {
				t.Errorf("New() should report the collision without suggesting show, got %v", err)
			}
			if _, _, err := Show(root, name); err == nil || strings.Contains(err.Error(), "awf new effort") {
				t.Errorf("Show() should reject occupied path without suggesting creation, got %v", err)
			}
			if _, err := AddWorktree(root, name, ""); err == nil || strings.Contains(err.Error(), "git worktree") {
				t.Errorf("AddWorktree() should reject before Git, got %v", err)
			}
			if _, err := Finish(root, name); err == nil {
				t.Error("Finish() accepted inactive directory")
			}
			if body, err := os.ReadFile(extra); err != nil || string(body) != "keep" {
				t.Errorf("original notes = %q, %v", body, err)
			}
			if _, err := os.Lstat(filepath.Join(root, ".awf", "effort-archive")); !os.IsNotExist(err) {
				t.Errorf("unexpected archive after refusal: %v", err)
			}
		})
	}
}

func TestUnsafeSlug(t *testing.T) {
	t.Parallel()

	for _, slug := range []string{"", ".", "..", "-leading", "_leading", "café", "bad slug", "bad\nslug", "nested/effort", `nested\effort`} {
		slug := slug
		t.Run(slug, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			if _, err := New(root, slug); err == nil || !strings.Contains(err.Error(), "invalid effort slug") {
				t.Fatalf("New(%q) error = %v, want unsafe slug error", slug, err)
			} else if !strings.Contains(err.Error(), "start") || !strings.Contains(err.Error(), "ASCII") {
				t.Errorf("missing first-character guidance: %v", err)
			}
			if _, _, err := Show(root, slug); err == nil || !strings.Contains(err.Error(), "invalid effort slug") {
				t.Fatalf("Show(%q) error = %v, want unsafe slug error", slug, err)
			}
			if _, err := Finish(root, slug); err == nil || !strings.Contains(err.Error(), "invalid effort slug") {
				t.Fatalf("Finish(%q) error = %v, want unsafe slug error", slug, err)
			}
		})
	}
}

func TestArchiveCollision(t *testing.T) {
	t.Parallel()

	t.Run("finish preserves active and archive", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		if _, err := New(root, "collision"); err != nil {
			t.Fatalf("New() error = %v", err)
		}
		archiveDirectory := filepath.Join(root, ".awf", "effort-archive", "collision")
		if err := os.MkdirAll(archiveDirectory, 0o755); err != nil {
			t.Fatalf("create archive collision: %v", err)
		}
		marker := filepath.Join(archiveDirectory, "existing.txt")
		if err := os.WriteFile(marker, []byte("keep"), 0o644); err != nil {
			t.Fatalf("write archive marker: %v", err)
		}

		if _, err := Finish(root, "collision"); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("Finish() error = %v, want archive collision", err)
		}
		if _, err := os.Stat(filepath.Join(root, ".awf", "efforts", "collision", "memory.md")); err != nil {
			t.Fatalf("active effort changed after collision: %v", err)
		}
		body, err := os.ReadFile(marker)
		if err != nil {
			t.Fatalf("read archive marker: %v", err)
		}
		if string(body) != "keep" {
			t.Fatalf("archive marker = %q, want keep", body)
		}
	})

	t.Run("new refuses archived slug", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		archiveDirectory := filepath.Join(root, ".awf", "effort-archive", "old")
		if err := os.MkdirAll(archiveDirectory, 0o755); err != nil {
			t.Fatalf("create archived effort: %v", err)
		}
		if _, err := New(root, "old"); err == nil || !strings.Contains(err.Error(), "already exists") {
			t.Fatalf("New() error = %v, want archive collision", err)
		}
		if _, err := os.Stat(filepath.Join(root, ".awf", "efforts", "old")); !os.IsNotExist(err) {
			t.Fatalf("active path after refused New() Stat error = %v, want not exist", err)
		}
	})
}

func TestRawMemoryAndExtraFilesSurviveFinish(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	memoryRelative, err := New(root, "raw")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	rawBody := []byte{'n', 'o', 't', ' ', 'm', 'a', 'r', 'k', 'd', 'o', 'w', 'n', 0, 0xff, '\n'}
	if err := os.WriteFile(filepath.Join(root, memoryRelative), rawBody, 0o644); err != nil {
		t.Fatalf("replace memory body: %v", err)
	}
	extraRelative := filepath.Join("scratch", "notes.bin")
	extraBody := []byte{0x00, 0x01, 0xfe, 0xff}
	extraPath := filepath.Join(root, ".awf", "efforts", "raw", extraRelative)
	if err := os.MkdirAll(filepath.Dir(extraPath), 0o755); err != nil {
		t.Fatalf("create extra-file directory: %v", err)
	}
	if err := os.WriteFile(extraPath, extraBody, 0o644); err != nil {
		t.Fatalf("write extra file: %v", err)
	}

	showPath, shownBody, err := Show(root, "raw")
	if err != nil {
		t.Fatalf("Show() error = %v", err)
	}
	if showPath != memoryRelative {
		t.Fatalf("Show() path = %q, want %q", showPath, memoryRelative)
	}
	if !bytes.Equal(shownBody, rawBody) {
		t.Fatalf("Show() body = %v, want %v", shownBody, rawBody)
	}

	archiveRelative, err := Finish(root, "raw")
	if err != nil {
		t.Fatalf("Finish() error = %v", err)
	}
	archivedMemory, err := os.ReadFile(filepath.Join(root, archiveRelative, "memory.md"))
	if err != nil {
		t.Fatalf("read archived memory: %v", err)
	}
	if !bytes.Equal(archivedMemory, rawBody) {
		t.Fatalf("archived memory = %v, want %v", archivedMemory, rawBody)
	}
	archivedExtra, err := os.ReadFile(filepath.Join(root, archiveRelative, extraRelative))
	if err != nil {
		t.Fatalf("read archived extra file: %v", err)
	}
	if !bytes.Equal(archivedExtra, extraBody) {
		t.Fatalf("archived extra = %v, want %v", archivedExtra, extraBody)
	}
}

func TestEffortsRefuseLinkedParents(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	memory, err := New(outside, "existing")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, ".awf"), filepath.Join(root, ".awf")); err != nil {
		t.Fatal(err)
	}
	if _, err := New(root, "other"); err == nil {
		t.Error("New followed a linked .awf")
	}
	if _, err := List(root); err == nil {
		t.Error("List followed a linked .awf")
	}
	if _, _, err := Show(root, "existing"); err == nil {
		t.Error("Show followed a linked .awf")
	}
	if _, err := Finish(root, "existing"); err == nil {
		t.Error("Finish followed a linked .awf")
	}
	if _, err := os.Stat(filepath.Join(outside, memory)); err != nil {
		t.Errorf("external memory missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outside, activePath("other"))); !os.IsNotExist(err) {
		t.Errorf("unexpected external effort: %v", err)
	}
}

func TestEffortsRefuseLinkedArchive(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	memory, err := New(root, "active")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, ".awf", "effort-archive")); err != nil {
		t.Fatal(err)
	}
	if _, err := Finish(root, "active"); err == nil {
		t.Error("Finish accepted a linked archive")
	}
	if _, _, err := Show(root, "missing"); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Errorf("Show() should reject a linked archive before advising creation, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, memory)); err != nil {
		t.Errorf("lost active effort: %v", err)
	}
}

func TestShowRefusesLinkedMemory(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	memory, err := New(outside, "existing")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(filepath.Join(root, memory)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, memory), filepath.Join(root, memory)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Show(root, "existing"); err == nil {
		t.Error("Show accepted a linked memory file")
	}
}

func TestMemorySize(t *testing.T) {
	t.Parallel()

	line := []byte("line\n")
	for _, tc := range []struct {
		name      string
		body      []byte
		lines     int
		oversized bool
	}{
		{"empty", nil, 0, false},
		{"unterminated final line", []byte("one\ntwo"), 2, false},
		{"at line limit", bytes.Repeat(line, MemoryLineLimit), MemoryLineLimit, false},
		{"over line limit", bytes.Repeat(line, MemoryLineLimit+1), MemoryLineLimit + 1, true},
		{"at byte limit", bytes.Repeat([]byte{'x'}, MemoryByteLimit), 1, false},
		{"over byte limit", bytes.Repeat([]byte{'x'}, MemoryByteLimit+1), 1, true},
	} {
		lines, size, oversized := MemorySize(tc.body)
		if lines != tc.lines || size != len(tc.body) || oversized != tc.oversized {
			t.Errorf("%s: MemorySize() = %d lines, %d bytes, oversized %t; want %d, %d, %t", tc.name, lines, size, oversized, tc.lines, len(tc.body), tc.oversized)
		}
	}
}
