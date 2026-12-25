package main

import (
	"os"
	"strings"
	"testing"

	awfdocs "github.com/hypnotox/agentic-workflows/internal/docs"
)

func TestCommandHelpRoutes(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	for _, name := range []string{
		"init", "render", "check", "resolve", "docs", "new", "effort", "version",
		"new effort", "new intent", "new spec", "new plan", "new adr", "new topic",
		"effort list", "effort show", "effort finish", "effort worktree", "effort worktree add",
	} {
		path := strings.Fields(name)
		code, want, err := runCLI(t, root, append([]string{"help"}, path...)...)
		if code != 0 || err != "" || !strings.HasPrefix(want, "Usage: awf "+name) || !strings.Contains(want, "Example") {
			t.Errorf("help %s = %d, %q, %q", name, code, want, err)
			continue
		}
		for _, flag := range []string{"-h", "--help"} {
			code, out, err := runCLI(t, root, append(path, flag)...)
			if code != 0 || err != "" || out != want {
				t.Errorf("%s %s = %d, %q, %q", name, flag, code, out, err)
			}
		}
	}
	for _, args := range [][]string{{"help", "new", "bogus"}, {"help", "effort", "worktree", "remove"}, {"help", "check", "extra"}} {
		if code, out, err := runCLI(t, root, args...); code != 2 || out != "" || err == "" {
			t.Errorf("%v = %d, %q, %q", args, code, out, err)
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("help changed the working directory: %v, %v", entries, err)
	}
}

func TestHelpDiscovery(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		command string
		terms   []string
	}{
		{"", []string{"Repository", "Knowledge", "Workflow", "--version", "awf help"}},
		{"init", []string{"render", ".awf/VERSION", "again"}},
		{"render", []string{".awf/VERSION", "unmarked"}},
		{"check", []string{"stdout", "stderr", "exit 1", "exit 2"}},
		{"new", []string{"ASCII", "repository root"}},
		{"new topic", []string{"ASCII", "./-", "**", "awf docs topics"}},
		{"effort list", []string{"slug", "empty"}},
		{"effort finish", []string{"archive", "slug"}},
	} {
		args := append([]string{"help"}, strings.Fields(tc.command)...)
		code, out, err := runCLI(t, root, args...)
		for _, term := range tc.terms {
			if code != 0 || err != "" || !strings.Contains(out, term) {
				t.Errorf("%v missing %q (%d, %q)", args, term, code, err)
			}
		}
	}
	_, guides, _ := runCLI(t, root, "docs", "--help")
	for _, name := range awfdocs.Names() {
		if !strings.Contains(guides, "  "+name+" ") {
			t.Errorf("missing help entry for %s", name)
		}
	}
	code, want, err := runCLI(t, root, "version")
	if code != 0 || err != "" || want == "" {
		t.Fatal("missing version")
	}
	if code, out, err := runCLI(t, root, "--version"); code != 0 || out != want || err != "" {
		t.Fatalf("--version = %d, %q, %q", code, out, err)
	}
}

func TestHelpAliases(t *testing.T) {
	root := t.TempDir()
	for _, alias := range []struct {
		name string
		want string
	}{
		{"--version", "version"}, {"--help", ""}, {"-h", ""}, {"help", ""},
	} {
		_, want, _ := runCLI(t, root, strings.Fields("help "+alias.want)...)
		for _, args := range [][]string{{"help", alias.name}, {alias.name, "--help"}} {
			if code, got, err := runCLI(t, root, args...); code != 0 || got != want || err != "" {
				t.Errorf("%v = %d, %q, %q", args, code, got, err)
			}
		}
	}
}

func TestTopicOptionsCannotCreateFiles(t *testing.T) {
	root := t.TempDir()
	for _, flag := range []string{"--help", "-h", "--dry-run", "--global"} {
		for _, patterns := range [][]string{{flag}, {"src/**", flag}} {
			args := append([]string{"new", "topic", "example"}, patterns...)
			code, out, err := runCLI(t, root, args...)
			if flag == "--help" || flag == "-h" {
				if code != 0 || err != "" || !strings.Contains(out, "Usage: awf new topic") {
					t.Errorf("%v = %d, %q, %q", args, code, out, err)
				}
			} else if code != 2 || out != "" || !strings.Contains(err, flag) || !strings.Contains(err, "awf help new topic") {
				t.Errorf("%v = %d, %q, %q", args, code, out, err)
			}
		}
	}
	if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
		t.Fatalf("option parsing changed checkout: %v, %v", entries, err)
	}
	if code, _, err := runCLI(t, root, "new", "topic", "example", "./--help"); code != 0 {
		t.Fatal(err)
	}
	if code, out, err := runCLI(t, root, "resolve", "./--help"); code != 0 || err != "" || !strings.Contains(out, "docs/topics/example.md") {
		t.Fatalf("literal option-like path = %d, %q, %q", code, out, err)
	}
}
