// Command awf delivers fixed workflows and routes authored project knowledge.
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/hypnotox/agentic-workflows/internal/artifactfs"
	awfdocs "github.com/hypnotox/agentic-workflows/internal/docs"
	"github.com/hypnotox/agentic-workflows/internal/effortfs"
	"github.com/hypnotox/agentic-workflows/internal/projector"
)

func main() {
	// A closed pipe must reach the same error path as other lost reports,
	// especially after a successful mutation.
	signal.Ignore(syscall.SIGPIPE)
	root, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "awf:", err)
		os.Exit(1)
	}
	os.Exit(run(root, os.Args, os.Stdout, os.Stderr))
}

type commandOutput struct {
	*bufio.Writer
	completed string // Set only by commands that have changed the filesystem.
}

func run(root string, args []string, stdout, stderr io.Writer) int {
	// bufio retains the first write error, including for large reports that
	// flush during dispatch. Check it once for all command and help paths.
	out := &commandOutput{Writer: bufio.NewWriter(stdout)}
	code := dispatch(root, args, out, stderr)
	if err := out.Flush(); err != nil {
		if out.completed != "" {
			return failure(stderr, fmt.Errorf("%s, but could not write stdout: %w", out.completed, err))
		}
		return failure(stderr, fmt.Errorf("write stdout: %w", err))
	}
	return code
}

func dispatch(root string, args []string, stdout *commandOutput, stderr io.Writer) int {
	if path, ok := helpRequest(args[1:]); ok {
		return runHelp(path, stdout, stderr)
	}

	switch args[1] {
	case "init", "render":
		if len(args) != 2 {
			return badArguments(stderr, "awf "+args[1], "awf help "+args[1])
		}
		render := projector.Render
		if args[1] == "init" {
			render = projector.Init
		}
		result, err := render(root)
		if err != nil {
			return renderFailure(stderr, result, err)
		}
		printRenderResult(stdout, result)
		return 0
	case "check":
		if len(args) != 2 {
			return badArguments(stderr, "awf check", "awf help check")
		}
		findings, err := projector.Check(root)
		if err != nil {
			return failure(stderr, err)
		}
		if len(findings) == 0 {
			fmt.Fprintln(stdout, "check: ok")
			return 0
		}
		fmt.Fprintln(stdout, "check: failed")
		for _, finding := range findings {
			fmt.Fprintf(stdout, "%s: %s\n", finding.Path, finding.Message)
		}
		return 1
	case "resolve":
		for _, value := range args[2:] {
			if strings.HasPrefix(value, "-") {
				return usage(stderr, fmt.Sprintf("unknown resolve option %q; usage: awf resolve [<path>...]; run `awf help resolve` for details", value))
			}
		}
		coverage, err := projector.Resolve(root, args[2:])
		if err != nil {
			return failure(stderr, err)
		}
		printResolution(stdout, coverage)
		return 0
	case "docs":
		return runDocs(args[2:], stdout, stderr)
	case "new":
		return runNew(root, args[2:], stdout, stderr)
	case "effort":
		return runEffort(root, args[2:], stdout, stderr)
	case "version", "--version":
		if len(args) != 2 {
			return badArguments(stderr, "awf version", "awf help version")
		}
		fmt.Fprintln(stdout, "version:", projector.Version)
		return 0
	default:
		return usage(stderr, fmt.Sprintf("unknown command %q; run `awf --help` for the command list", args[1]))
	}
}

func runDocs(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 {
		return badArguments(stderr, docsSynopsis, "awf help docs")
	}
	name := ""
	if len(args) == 1 {
		name = args[0]
	}
	page, ok := awfdocs.Page(name)
	if !ok {
		return usage(stderr, fmt.Sprintf("unknown documentation page %q; usage: %s; run `awf docs` for the overview", name, docsSynopsis))
	}
	_, _ = stdout.Write(page)
	if len(page) > 0 && page[len(page)-1] != '\n' {
		fmt.Fprintln(stdout)
	}
	return 0
}

func runNew(root string, args []string, stdout *commandOutput, stderr io.Writer) int {
	if len(args) == 0 {
		writeText(stdout, newHelp)
		return 0
	}

	kind := args[0]
	switch kind {
	case "topic":
		if len(args) < 3 {
			return badArguments(stderr, "awf new topic <id> <pattern>...", "awf help new topic")
		}
	case "effort", "intent", "spec", "plan", "adr":
		if len(args) != 2 {
			return badArguments(stderr, "awf new "+kind+" <slug>", "awf help new "+kind)
		}
	default:
		return usage(stderr, fmt.Sprintf("unknown new command %q. Run `awf help new` for the list", kind))
	}
	for _, arg := range args[1:] {
		if strings.HasPrefix(arg, "-") {
			return usage(stderr, fmt.Sprintf("unknown new %s option %q. Run `awf help new %s` for details", kind, arg, kind))
		}
	}

	var created string
	var err error
	label := kind
	switch kind {
	case "effort":
		primary, rootErr := effortfs.Root(root)
		if rootErr != nil {
			return failure(stderr, rootErr)
		}
		label = "memory"
		created, err = effortfs.New(primary, args[1])
		created = effortDisplayPath(root, primary, created)
	case "intent":
		created, err = artifactfs.NewIntent(root, args[1])
	case "spec":
		created, err = artifactfs.NewSpec(root, args[1])
	case "plan":
		created, err = artifactfs.NewPlan(root, args[1])
	case "adr":
		created, err = artifactfs.NewADR(root, args[1])
	case "topic":
		created, err = artifactfs.NewTopic(root, args[1], args[2:])
	}
	if err != nil {
		return failure(stderr, err)
	}
	stdout.completed = "created " + filepathSlash(created)
	fmt.Fprintln(stdout, label+":", filepathSlash(created))
	return 0
}

func runEffort(root string, args []string, stdout *commandOutput, stderr io.Writer) int {
	if len(args) == 0 {
		writeText(stdout, effortHelp)
		return 0
	}
	switch args[0] {
	case "list":
		if len(args) != 1 {
			return badArguments(stderr, "awf effort list", "awf help effort list")
		}
	case "show", "finish":
		if len(args) != 2 {
			return badArguments(stderr, "awf effort "+args[0]+" <slug>", "awf help effort "+args[0])
		}
	case "worktree":
		return runEffortWorktree(root, args[1:], stdout, stderr)
	default:
		return usage(stderr, fmt.Sprintf("unknown effort command %q; expected list, show, finish, or worktree; run `awf help effort` for details", args[0]))
	}
	primary, err := effortfs.Root(root)
	if err != nil {
		return failure(stderr, err)
	}
	switch args[0] {
	case "list":
		slugs, err := effortfs.List(primary)
		if err != nil {
			return failure(stderr, err)
		}
		for _, slug := range slugs {
			fmt.Fprintln(stdout, slug)
		}
		return 0
	case "show":
		path, body, err := effortfs.Show(primary, args[1])
		if err != nil {
			return failure(stderr, err)
		}
		if lines, size, oversized := effortfs.MemorySize(body); oversized {
			fmt.Fprintf(stderr, "warning: memory is %d lines and %d bytes, over the limit of %d lines or %d bytes; compact it before adding more (see `awf docs effort`)\n", lines, size, effortfs.MemoryLineLimit, effortfs.MemoryByteLimit)
		}
		fmt.Fprintln(stdout, "memory:", filepathSlash(effortDisplayPath(root, primary, path)))
		fmt.Fprintln(stdout)
		_, _ = stdout.Write(body)
		if len(body) > 0 && body[len(body)-1] != '\n' {
			fmt.Fprintln(stdout)
		}
		return 0
	case "finish":
		path, err := effortfs.Finish(primary, args[1])
		if err != nil {
			return failure(stderr, err)
		}
		archive := filepathSlash(effortDisplayPath(root, primary, path))
		stdout.completed = "archived effort at " + archive
		fmt.Fprintln(stdout, "archive:", archive)
		return 0
	default:
		return usage(stderr, fmt.Sprintf("unknown effort command %q; run `awf help effort` for details", args[0]))
	}
}

func runEffortWorktree(root string, args []string, stdout *commandOutput, stderr io.Writer) int {
	if len(args) == 0 {
		writeText(stdout, worktreeHelp)
		return 0
	}
	if args[0] != "add" {
		return usage(stderr, fmt.Sprintf("unknown effort worktree command %q. Run `awf help effort worktree` for details", args[0]))
	}
	if len(args) > 2 && args[2] != "--suffix" {
		return usage(stderr, fmt.Sprintf("unexpected worktree argument %q. Use --suffix <suffix> or run `awf help effort worktree add`", args[2]))
	}
	if len(args) != 2 && len(args) != 4 {
		return badArguments(stderr, "awf effort worktree add <effort-slug> [--suffix <suffix>]", "awf effort worktree add --help")
	}
	suffix := ""
	if len(args) == 4 {
		suffix = args[3]
		if suffix == "" {
			return usage(stderr, "worktree suffix cannot be empty; omit --suffix for the default checkout")
		}
	}
	primary, err := effortfs.Root(root)
	if err != nil {
		return failure(stderr, err)
	}
	worktree, err := effortfs.AddWorktree(primary, args[1], suffix)
	if err != nil {
		return failure(stderr, err)
	}
	stdout.completed = "created worktree " + filepathSlash(worktree.Path) + " on branch " + worktree.Branch
	fmt.Fprintln(stdout, "worktree:", filepathSlash(worktree.Path))
	fmt.Fprintln(stdout, "branch:", worktree.Branch)
	fmt.Fprintln(stdout, "memory:", filepathSlash(worktree.MemoryPath))
	return 0
}

func effortDisplayPath(caller, primary, path string) string {
	if caller != primary {
		return filepath.Join(primary, path)
	}
	return path
}

func printResolution(stdout io.Writer, coverage projector.Coverage) {
	numbers := make(map[string]int)
	var references []projector.TopicMatch
	printMatches := func(matches []projector.TopicMatch) {
		if len(matches) == 0 {
			fmt.Fprintln(stdout, "none")
			return
		}
		for i, match := range matches {
			number := numbers[match.ID]
			if number == 0 {
				references = append(references, match)
				number = len(references)
				numbers[match.ID] = number
			}
			if i > 0 {
				fmt.Fprint(stdout, ", ")
			}
			fmt.Fprintf(stdout, "[%d]", number)
		}
		fmt.Fprintln(stdout)
	}

	fmt.Fprintln(stdout, "globals:")
	fmt.Fprint(stdout, "  ")
	printMatches(coverage.Globals)
	if len(coverage.Paths) > 0 {
		fmt.Fprintln(stdout, "\npaths:")
		for _, entry := range coverage.Paths {
			fmt.Fprintf(stdout, "  %q: ", entry.Path)
			printMatches(entry.Matches)
		}
	}
	fmt.Fprintln(stdout, "\nreferences:")
	if len(references) == 0 {
		fmt.Fprintln(stdout, "  none")
		return
	}
	for i, match := range references {
		label := fmt.Sprintf("  [%d] ", i+1)
		fmt.Fprintf(stdout, "%s%s — %s\n", label, match.ID, match.SourcePath)
		// One line per description keeps the report line-oriented; a topic
		// without a string description gets no description line.
		if description := strings.Join(strings.Fields(match.Description), " "); description != "" {
			fmt.Fprintf(stdout, "%s%s\n", strings.Repeat(" ", len(label)), description)
		}
	}
}

func renderFailure(stderr io.Writer, result projector.RenderResult, err error) int {
	code := failure(stderr, err)
	if len(result.Changed) > 0 {
		for _, path := range result.Changed {
			fmt.Fprintln(stderr, "already rendered:", path)
		}
		fmt.Fprintln(stderr, "Fix the reported problem and rerun `awf render`.")
	}
	return code
}

func printRenderResult(stdout *commandOutput, result projector.RenderResult) {
	if len(result.Changed) == 0 {
		fmt.Fprintln(stdout, "render: up to date")
	} else {
		stdout.completed = "updated generated files"
		for _, path := range result.Changed {
			fmt.Fprintln(stdout, "rendered:", path)
		}
	}
	for _, path := range result.Unmanaged {
		fmt.Fprintln(stdout, "unmanaged AWF-marked file:", path)
	}
}

func filepathSlash(path string) string {
	return strings.ReplaceAll(path, `\`, "/")
}

func writeText(writer io.Writer, text string) {
	_, _ = io.WriteString(writer, text)
}

func usage(stderr io.Writer, message string) int {
	fmt.Fprintln(stderr, "awf:", message)
	return 2
}

// badArguments reports a wrong argument count with the command's synopsis and
// the help page that explains it.
func badArguments(stderr io.Writer, synopsis, help string) int {
	fmt.Fprintf(stderr, "awf: wrong number of arguments; usage: %s\nrun `%s` for details\n", synopsis, help)
	return 2
}

func failure(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "awf:", err)
	return 1
}
