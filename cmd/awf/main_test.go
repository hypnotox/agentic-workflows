package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	awfdocs "github.com/hypnotox/agentic-workflows/internal/docs"
	"github.com/hypnotox/agentic-workflows/internal/effortfs"
	"github.com/hypnotox/agentic-workflows/internal/knowledge"
	"github.com/hypnotox/agentic-workflows/internal/testgit"
)

func TestDocsAvailableWithoutProjectStateOrMutation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	invalidSource := filepath.Join(root, ".awf", "project.md")
	if err := os.MkdirAll(filepath.Dir(invalidSource), 0o755); err != nil {
		t.Fatal(err)
	}
	before := []byte("not valid frontmatter\n")
	if err := os.WriteFile(invalidSource, before, 0o644); err != nil {
		t.Fatal(err)
	}

	for _, name := range append(awfdocs.Names(), "") {
		args := []string{"docs"}
		if name != "" {
			args = append(args, name)
		}
		want, ok := awfdocs.Page(name)
		if !ok {
			t.Fatalf("missing embedded page %q", name)
		}
		wantOutput := string(want)
		if len(want) > 0 && want[len(want)-1] != '\n' {
			wantOutput += "\n"
		}
		code, stdout, stderr := runCLI(t, root, args...)
		if code != 0 || stderr != "" || stdout != wantOutput {
			t.Errorf("%v = code %d, stdout %q, stderr %q, want %q", args, code, stdout, stderr, wantOutput)
		}
	}

	after, err := os.ReadFile(invalidSource)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("docs changed source: %q, %v", after, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != ".awf" {
		t.Fatalf("docs changed repository entries: %v, %v", entries, err)
	}
	sourceEntries, err := os.ReadDir(filepath.Dir(invalidSource))
	if err != nil || len(sourceEntries) != 1 || sourceEntries[0].Name() != "project.md" {
		t.Fatalf("docs changed .awf entries: %v, %v", sourceEntries, err)
	}
}

func TestDocsHelpAndUsage(t *testing.T) {
	const synopsis = "awf docs [integration|migrate|knowledge|agents|topics|effort|changes|adr|completion]"
	for _, args := range [][]string{{"docs", "--help"}, {"help", "docs"}} {
		code, stdout, stderr := runCLI(t, t.TempDir(), args...)
		if code != 0 || stderr != "" || !strings.Contains(stdout, synopsis) {
			t.Errorf("%v = code %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
	for _, args := range [][]string{{"docs", "unknown"}, {"docs", "topics", "extra"}} {
		code, stdout, stderr := runCLI(t, t.TempDir(), args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, "awf:") || !strings.Contains(stderr, synopsis) {
			t.Errorf("%v = code %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
}

func TestCommandHelpCarriesContractsGuidesDelegate(t *testing.T) {
	// The workflow guides send agents to command help for argument and output
	// rules, so each help page must keep describing the contract it owns.
	for _, tc := range []struct {
		args  []string
		terms []string
	}{
		{[]string{"help", "resolve"}, []string{"globals only", "none", "absolute", "option-like", "numbered references", "description"}},
		{[]string{"help", "new"}, []string{"never replaces", "index or log", "placeholder description", "global topic", "Quote glob", "awf docs adr", "awf docs knowledge"}},
		{[]string{"help", "effort"}, []string{"primary checkout", ".awf/effort-archive/<slug>", "worktree add", "default", fmt.Sprintf("exceeds %d lines or %d bytes", effortfs.MemoryLineLimit, effortfs.MemoryByteLimit), "stderr"}},
		{[]string{"effort", "worktree", "add", "--help"}, []string{"committed HEAD", "not copied", "ASCII letter or number", "refused"}},
		{[]string{"help", "check"}, []string{"decision_status", "topic selectors", "awf docs knowledge"}},
	} {
		code, stdout, stderr := runCLI(t, t.TempDir(), tc.args...)
		if code != 0 || stderr != "" {
			t.Fatalf("%v = code %d, stderr %q", tc.args, code, stderr)
		}
		for _, term := range tc.terms {
			if !strings.Contains(stdout, term) {
				t.Errorf("%v help lacks %q:\n%s", tc.args, term, stdout)
			}
		}
	}
}

func TestInitRenderCheckRoundTripWithoutGit(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	t.Setenv("PATH", t.TempDir())

	code, stdout, stderr := runCLI(t, root, "init")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "rendered: .awf/VERSION") {
		t.Fatalf("init = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if _, err := os.Stat(filepath.Join(root, ".git")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("init created Git state: %v", err)
	}

	code, stdout, stderr = runCLI(t, root, "check")
	if code != 0 || stdout != "check: ok\n" || stderr != "" {
		t.Fatalf("check = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "render")
	if code != 0 || stdout != "render: up to date\n" || stderr != "" {
		t.Fatalf("repeat render = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func isolateIgnoreConfig(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
}

func TestPartialInstallReportsCompletedWrites(t *testing.T) {
	isolateIgnoreConfig(t)
	for _, command := range []string{"init", "render"} {
		t.Run(command, func(t *testing.T) {
			root := t.TempDir()
			blocked := filepath.Join(root, ".awf")
			if err := os.Mkdir(blocked, 0o555); err != nil {
				t.Fatal(err)
			}
			defer os.Chmod(blocked, 0o755)
			if file, err := os.CreateTemp(blocked, "probe"); err == nil {
				file.Close()
				t.Skip("requires permission enforcement")
			}
			code, out, stderr := runCLI(t, root, command)
			if code != 1 || out != "" || !strings.Contains(stderr, ".awf/.gitignore") || !strings.Contains(stderr, "awf render") {
				t.Fatalf("partial %s = %d, %q, %q", command, code, out, stderr)
			}
			files, err := filepath.Glob(filepath.Join(root, ".agents", "skills", "*", "SKILL.md"))
			if err != nil || len(files) == 0 {
				t.Fatalf("expected partial installation: %v, %v", files, err)
			}
			for _, path := range files {
				if !strings.Contains(stderr, strings.TrimPrefix(path, root+"/")) {
					t.Errorf("missing completed write %q in %q", path, stderr)
				}
			}
		})
	}
}

func TestRenderReportsAndCheckFailsUnmanagedMarker(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	if code, _, stderr := runCLI(t, root, "init"); code != 0 {
		t.Fatal(stderr)
	}
	oldPath := filepath.Join(root, "old.md")
	if err := os.WriteFile(oldPath, []byte("<!-- GENERATED by awf: do not edit; change .awf/ and run `awf render` -->\nold\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI(t, root, "render")
	if code != 0 || stderr != "" || !strings.Contains(stdout, "unmanaged AWF-marked file: old.md") {
		t.Fatalf("render = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "check")
	if code != 1 || stderr != "" || !strings.Contains(stdout, "old.md: unmanaged file still carries an AWF ownership marker; delete it") {
		t.Fatalf("check = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	if err := os.WriteFile(oldPath, []byte("ordinary file\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI(t, root, "check")
	if code != 0 || stdout != "check: ok\n" || stderr != "" {
		t.Fatalf("check after ownership removal = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestResolveCLI(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	if code, _, stderr := runCLI(t, root, "init"); code != 0 {
		t.Fatal(stderr)
	}
	code, stdout, stderr := runCLI(t, root, "resolve")
	if code != 0 || stdout != "globals:\n  none\n\nreferences:\n  none\n" || stderr != "" {
		t.Fatalf("resolve without globals = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	topicPath := filepath.Join(root, "docs", "topics", "code", "render.md")
	if err := os.MkdirAll(filepath.Dir(topicPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(topicPath, []byte("---\ndescription: Render guidance.\npaths: [internal/projector/**]\n---\n# Render\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sharedPath := filepath.Join(root, "docs", "topics", "shared.md")
	if err := os.WriteFile(sharedPath, []byte("---\npaths: [internal/**]\n---\n# Shared\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	globalPath := filepath.Join(root, "docs", "topics", "global.md")
	if err := os.WriteFile(globalPath, []byte("---\ndescription: |-\n  Global\n  guidance.\npaths: ['**']\n---\n# Global\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr = runCLI(t, root, "resolve")
	want := "globals:\n  [1]\n\nreferences:\n  [1] global — docs/topics/global.md\n      Global guidance.\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("resolve globals = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", `internal\\projector\\new.go`, "README.md", "internal/projector/new.go")
	want = "globals:\n  [1]\n\npaths:\n  \"internal/projector/new.go\": [2], [3]\n  \"README.md\": none\n  \"internal/projector/new.go\": [2], [3]\n\nreferences:\n  [1] global — docs/topics/global.md\n      Global guidance.\n  [2] code/render — docs/topics/code/render.md\n      Render guidance.\n  [3] shared — docs/topics/shared.md\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("resolve = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "internal/other/new.go", "internal/projector/new.go")
	want = "globals:\n  [1]\n\npaths:\n  \"internal/other/new.go\": [2]\n  \"internal/projector/new.go\": [3], [2]\n\nreferences:\n  [1] global — docs/topics/global.md\n      Global guidance.\n  [2] shared — docs/topics/shared.md\n  [3] code/render — docs/topics/code/render.md\n      Render guidance.\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("first-use resolve = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "line\nbreak")
	want = "globals:\n  [1]\n\npaths:\n  \"line\\nbreak\": none\n\nreferences:\n  [1] global — docs/topics/global.md\n      Global guidance.\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("escaped resolve = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "--coverage", "internal/projector/new.go")
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("former coverage flag = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "--unknown")
	if code != 2 || stdout != "" || stderr == "" {
		t.Fatalf("unsupported resolve option = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for _, arg := range []string{".", "src/.."} {
		code, stdout, stderr = runCLI(t, root, "resolve", arg)
		if code != 1 || stdout != "" || !strings.Contains(stderr, arg) || !strings.Contains(stderr, "awf resolve") ||
			!strings.Contains(stderr, "global") || !strings.Contains(stderr, "path") || !strings.Contains(stderr, "specific") {
			t.Errorf("resolve %q = code %d, stdout %q, stderr %q, want global and path-specific hints", arg, code, stdout, stderr)
		}
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "internal/projector/new.go", "../escape")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "../escape") {
		t.Fatalf("invalid resolve path = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if err := os.WriteFile(globalPath, []byte("malformed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "internal/projector/new.go")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "docs/topics/global.md") {
		t.Fatalf("malformed topic resolve = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	if err := os.Remove(globalPath); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "README.md")
	want = "globals:\n  none\n\npaths:\n  \"README.md\": none\n\nreferences:\n  none\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("resolve none = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestArtifactCreationCLI(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	if code, _, stderr := runCLI(t, root, "init"); code != 0 {
		t.Fatal(stderr)
	}
	for _, kind := range []string{"intent", "spec"} {
		code, stdout, stderr := runCLI(t, root, "new", kind, "simple")
		want := kind + ": docs/changes/simple/" + kind + ".md\n"
		if code != 0 || stdout != want || stderr != "" {
			t.Fatalf("new %s = code %d, stdout %q, stderr %q", kind, code, stdout, stderr)
		}
	}
	code, stdout, stderr := runCLI(t, root, "new", "plan", "simple")
	if code != 0 || stdout != "plan: docs/plans/simple.md\n" || stderr != "" {
		t.Fatalf("new plan = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "new", "adr", "simple-choice")
	if code != 0 || stdout != "adr: docs/decisions/simple-choice.md\n" || stderr != "" {
		t.Fatalf("new adr = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "new", "topic", "nested/generated", "generated/**")
	if code != 0 || stdout != "topic: docs/topics/nested/generated.md\n" || stderr != "" {
		t.Fatalf("new topic = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "resolve", "generated/future.txt")
	prompt, ok := knowledge.StarterDescription("topic")
	if !ok {
		t.Fatal("missing topic starter description")
	}
	if code != 0 || stdout != "globals:\n  none\n\npaths:\n  \"generated/future.txt\": [1]\n\nreferences:\n  [1] nested/generated — docs/topics/nested/generated.md\n      "+prompt+"\n" || stderr != "" {
		t.Fatalf("resolve created topic = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	code, stdout, stderr = runCLI(t, root, "check")
	if code != 1 || !strings.HasPrefix(stdout, "check: failed\n") || stderr != "" {
		t.Fatalf("check with unedited starters = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for _, relative := range []string{"docs/changes/simple/intent.md", "docs/changes/simple/spec.md", "docs/plans/simple.md", "docs/decisions/simple-choice.md", "docs/topics/nested/generated.md"} {
		if !strings.Contains(stdout, relative+": AWF description is still the starter prompt") {
			t.Errorf("check omitted unedited starter %s: %s", relative, stdout)
		}
	}

	artifacts := map[string][]byte{
		filepath.Join("docs", "changes", "simple", "intent.md"):   []byte("<!-- GENERATED by awf; remove this comment to take ownership -->\nauthored intent\n"),
		filepath.Join("docs", "changes", "simple", "spec.md"):     []byte("edited specification\n"),
		filepath.Join("docs", "plans", "simple.md"):               []byte("edited plan\n"),
		filepath.Join("docs", "plans", "existing.md"):             []byte("existing tracked plan\n"),
		filepath.Join("docs", "decisions", "simple-choice.md"):    []byte("edited adr\n"),
		filepath.Join("docs", "topics", "nested", "generated.md"): []byte("---\npaths: ['generated/**']\n---\n# Edited topic\n"),
		filepath.Join("docs", "ordinary.md"):                      []byte("ordinary documentation, not a topic\n"),
	}
	for relative, body := range artifacts {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, relative)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, relative), body, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	code, _, stderr = runCLI(t, root, "render")
	if code != 0 || stderr != "" {
		t.Fatalf("render with artifacts = code %d, stderr %q", code, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "check")
	if code != 1 || !strings.HasPrefix(stdout, "check: failed\n") || stderr != "" {
		t.Fatalf("check with invalid authored metadata = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	for relative, want := range artifacts {
		if !strings.Contains(stdout, filepath.ToSlash(relative)+": ") {
			t.Errorf("check omitted invalid concept %s: %s", relative, stdout)
		}
		got, err := os.ReadFile(filepath.Join(root, relative))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("artifact %s after render/check = %q, %v", relative, got, err)
		}
	}
}

func TestEffortCLIFromLinkedCheckout(t *testing.T) {
	// A caller such as a Git hook can supply an index outside the fixture.
	index := filepath.Join(t.TempDir(), "caller-index")
	t.Setenv("GIT_INDEX_FILE", index)
	root := testgit.New(t)
	t.Setenv("GIT_TRACE", "1")
	runOK := func(caller string, args ...string) string {
		t.Helper()
		code, out, stderr := runCLI(t, caller, args...)
		if code != 0 || stderr != "" {
			t.Fatalf("%v = %d, %s", args, code, stderr)
		}
		return out
	}
	runOK(root, "new", "effort", "shared")
	linked := filepath.Join(root, ".awf", "worktrees", "shared.tests")
	memory := filepath.Join(root, ".awf", "efforts", "shared", "memory.md")
	if got := runOK(root, "effort", "worktree", "add", "shared", "--suffix", "tests"); got != "worktree: "+linked+"\nbranch: awf/shared/tests\nmemory: "+memory+"\n" {
		t.Fatalf("unexpected worktree report: %q", got)
	}
	if got := runOK(linked, "effort", "show", "shared"); !strings.HasPrefix(got, "memory: "+memory+"\n\n") {
		t.Fatalf("unexpected memory path: %q", got)
	}
	runOK(linked, "new", "plan", "local")
	if _, err := os.Stat(filepath.Join(linked, "docs/plans/local.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "docs/plans/local.md")); !os.IsNotExist(err) {
		t.Fatalf("plan in primary checkout: %v", err)
	}
	runOK(linked, "effort", "finish", "shared")
	archive := filepath.Join(root, ".awf", "effort-archive", "shared")
	for _, args := range [][]string{{"effort", "show", "shared"}, {"new", "effort", "shared"}} {
		if code, out, err := runCLI(t, linked, args...); code != 1 || out != "" || !strings.Contains(err, archive) {
			t.Errorf("%v from linked checkout = %d, %q, %q, want primary archive %s", args, code, out, err, archive)
		}
	}
	if got := runOK(root, "effort", "list"); got != "" {
		t.Fatalf("unexpected efforts after finish: %q", got)
	}
	if _, err := os.Stat(index); !os.IsNotExist(err) {
		t.Fatalf("unexpected caller index after Git operations: %v", err)
	}
}

func TestEffortListDistinguishesNoneFromEmpty(t *testing.T) {
	root := t.TempDir()
	if code, out, err := runCLI(t, root, "effort", "list"); code != 0 || out != "" || err != "" {
		t.Errorf("empty list = %d, %q, %q", code, out, err)
	}
	if code, _, err := runCLI(t, root, "new", "effort", "none"); code != 0 {
		t.Fatal(err)
	}
	if code, out, err := runCLI(t, root, "effort", "list"); code != 0 || out != "none\n" || err != "" {
		t.Errorf("one effort = %d, %q, %q", code, out, err)
	}
}

func TestEffortCLI(t *testing.T) {
	root := t.TempDir()
	code, stdout, stderr := runCLI(t, root, "new", "effort", "simple")
	if code != 0 || stdout != "memory: .awf/efforts/simple/memory.md\n" || stderr != "" {
		t.Fatalf("new effort = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	memoryBody := []byte{'o', 'p', 'a', 'q', 'u', 'e', 0, 0xff, '\n'}
	if err := os.WriteFile(filepath.Join(root, ".awf", "efforts", "simple", "memory.md"), memoryBody, 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI(t, root, "effort", "list")
	if code != 0 || stdout != "simple\n" || stderr != "" {
		t.Fatalf("effort list = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runCLI(t, root, "effort", "show", "simple")
	wantShow := "memory: .awf/efforts/simple/memory.md\n\n" + string(memoryBody)
	if code != 0 || stdout != wantShow || stderr != "" {
		t.Fatalf("effort show = code %d, stdout %q, stderr %q, want %q", code, stdout, stderr, wantShow)
	}
	// An oversized memory still prints unchanged on stdout and exits 0; the
	// compaction warning goes to stderr.
	largeBody := bytes.Repeat([]byte("line\n"), effortfs.MemoryLineLimit+1)
	if err := os.WriteFile(filepath.Join(root, ".awf", "efforts", "simple", "memory.md"), largeBody, 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI(t, root, "effort", "show", "simple")
	wantShow = "memory: .awf/efforts/simple/memory.md\n\n" + string(largeBody)
	wantWarning := fmt.Sprintf("warning: memory is %d lines and %d bytes, over the limit of %d lines or %d bytes; compact it before adding more (see `awf docs effort`)\n", effortfs.MemoryLineLimit+1, len(largeBody), effortfs.MemoryLineLimit, effortfs.MemoryByteLimit)
	if code != 0 || stdout != wantShow || stderr != wantWarning {
		t.Fatalf("oversized effort show = code %d, stdout %q, stderr %q, want stderr %q", code, stdout, stderr, wantWarning)
	}
	code, stdout, stderr = runCLI(t, root, "effort", "finish", "simple")
	if code != 0 || stdout != "archive: .awf/effort-archive/simple\n" || stderr != "" {
		t.Fatalf("effort finish = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestTrackedDocumentCommandsRejectWrongArgumentCounts(t *testing.T) {
	for _, kind := range []string{"intent", "spec", "plan"} {
		for _, args := range [][]string{{"new", kind}, {"new", kind, "slug", "extra"}} {
			root := t.TempDir()
			code, stdout, stderr := runCLI(t, root, args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, "usage: awf new "+kind+" <slug>") {
				t.Fatalf("%v = code %d, stdout %q, stderr %q", args, code, stdout, stderr)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatalf("invalid command mutated checkout: %v, %v", entries, err)
			}
		}
	}
}

func TestRetiredCreationRoutesAreNotAliases(t *testing.T) {
	for _, args := range [][]string{{"effort", "new", "old"}, {"plan", "new", "old"}, {"adr", "new", "old"}} {
		code, stdout, stderr := runCLI(t, t.TempDir(), args...)
		if code != 2 || stdout != "" || stderr == "" {
			t.Errorf("retired route %v = code %d, stdout %q, stderr %q", args, code, stdout, stderr)
		}
	}
}

func TestErrorsNameTheFailureAndNextStep(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		args  []string
		code  int
		terms []string
	}{
		{[]string{"effort", "show", "missing"}, 1, []string{`"missing"`, "awf effort list", "awf new effort"}},
		{[]string{"effort", "finish", "missing"}, 1, []string{`"missing"`, "awf effort list", "awf new effort"}},
		{[]string{"effort", "show"}, 2, []string{"usage: awf effort show <slug>", "awf help effort show"}},
		{[]string{"new", "intent"}, 2, []string{"usage: awf new intent <slug>", "awf help new intent"}},
		{[]string{"check", "extra"}, 2, []string{"usage: awf check", "awf help check"}},
		{[]string{"effort", "worktree", "add"}, 2, []string{"usage: awf effort worktree add", "awf effort worktree add --help"}},
		{[]string{"effort", "worktree", "remove"}, 2, []string{`"remove"`, "awf help effort worktree"}},
		{[]string{"effort", "worktree", "add", "x", "--suf", "y"}, 2, []string{`"--suf"`, "--suffix"}},
		{[]string{"new", "unknown", "--x"}, 2, []string{`"unknown"`, "awf help new"}},
		{[]string{"new", "unknown"}, 2, []string{`"unknown"`, "awf help new"}},
		{[]string{"help", "unknown"}, 2, []string{`"unknown"`, "awf --help"}},
	} {
		code, stdout, stderr := runCLI(t, root, tc.args...)
		if code != tc.code || stdout != "" {
			t.Errorf("%v = code %d, stdout %q, stderr %q", tc.args, code, stdout, stderr)
		}
		for _, term := range tc.terms {
			if !strings.Contains(stderr, term) {
				t.Errorf("%v error lacks %q: %q", tc.args, term, stderr)
			}
		}
	}
}

func TestUsageAndOperationalFailuresUseStderr(t *testing.T) {
	code, stdout, stderr := runCLI(t, t.TempDir(), "unknown")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "unknown command") {
		t.Fatalf("unknown = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".awf"), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI(t, root, "check")
	if code != 1 || stdout != "" || !strings.Contains(stderr, ".awf/") {
		t.Fatalf("check with filesystem error = code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// failAfter models a downstream consumer that closes after n bytes.
type failAfter int

func (n *failAfter) Write(p []byte) (int, error) {
	if len(p) > int(*n) {
		return int(*n), io.ErrClosedPipe
	}
	*n -= failAfter(len(p))
	return len(p), nil
}

func TestStdoutFailure(t *testing.T) {
	isolateIgnoreConfig(t)
	root := t.TempDir()
	for _, tc := range []struct {
		command string
		limit   failAfter
		change  string
	}{
		{"check", 7, ""}, // Findings already give status 1. Also report the lost output.
		{"init", 0, "generated files"},
		{"check", 0, ""},
		{"render", 0, ""},
		{"resolve example", 10, ""},
		{"version", 0, ""},
		{"help", 0, ""},
		{"new --help", 0, ""},
		{"docs integration", 100, ""},
		{"new plan saved", 1, "created docs/plans/saved.md"},
		{"new effort smoke", 0, "created .awf/efforts/smoke/memory.md"},
		{"effort show smoke", 3, ""},
		{"effort finish smoke", 0, "archived"},
	} {
		var stderr bytes.Buffer
		args := strings.Fields("awf " + tc.command)
		code := run(root, args, &tc.limit, &stderr)
		msg := stderr.String()
		if code != 1 || !strings.Contains(msg, "stdout") || !strings.Contains(msg, io.ErrClosedPipe.Error()) || !strings.Contains(msg, tc.change) {
			t.Errorf("%s = %d, %q, want output failure with %q", tc.command, code, msg, tc.change)
		}
		if tc.change == "" && (strings.Contains(msg, "created") || strings.Contains(msg, "generated files")) {
			t.Errorf("%s falsely reported changes: %s", tc.command, msg)
		}
	}
	for _, name := range []string{"docs/plans/saved.md", ".awf/effort-archive/smoke/memory.md"} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Error(err)
		}
	}
}

func runCLI(t *testing.T, root string, arguments ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := append([]string{"awf"}, arguments...)
	code := run(root, args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}
