package main

import (
	"fmt"
	"io"
	"slices"
	"strings"

	awfdocs "github.com/hypnotox/agentic-workflows/internal/docs"
	"github.com/hypnotox/agentic-workflows/internal/effortfs"
)

// Recognize help before validating operands or touching the repository.
// A flag after an operand still targets the command, as in new topic api --help.
func helpRequest(args []string) ([]string, bool) {
	if len(args) == 0 {
		return nil, true
	}
	if args[0] == "help" {
		return args[1:], true
	}
	i := slices.IndexFunc(args, func(arg string) bool { return arg == "-h" || arg == "--help" })
	if i < 0 {
		return nil, false
	}
	if i == 0 {
		return args[1:], true
	}
	depth := 1
	if args[0] == "new" || args[0] == "effort" {
		depth = 2
		if args[0] == "effort" && args[1] == "worktree" {
			depth = 3
		}
	}
	return args[:min(i, depth)], true
}

func runHelp(path []string, stdout, stderr io.Writer) int {
	name := strings.Join(path, " ")
	page, ok := helpPages[name]
	if !ok {
		return usage(stderr, fmt.Sprintf("unknown command %q. Run `awf --help` for the command list", name))
	}
	writeText(stdout, page)
	return 0
}

var helpPages = map[string]string{
	"":          globalHelp,
	"help":      globalHelp,
	"--help":    globalHelp,
	"-h":        globalHelp,
	"--version": versionHelp,
	"init":      initHelp,
	"render":    renderHelp,
	"check":     checkHelp,
	"resolve":   resolveHelp,
	"docs":      docsHelp(),
	"version":   versionHelp,
	"new":       newHelp,
	"new effort": "Usage: awf new effort <slug>\n\n" + effortRoot +
		"Creates .awf/efforts/<slug>/memory.md and prints its path. Active and archived slugs cannot be reused.\n" +
		slugRules + "\nExample: awf new effort parser\nSee awf docs effort.\n",
	"new intent": documentHelp("intent", "docs/changes/<slug>/intent.md", "changes"),
	"new spec":   documentHelp("spec", "docs/changes/<slug>/spec.md", "changes"),
	"new plan":   documentHelp("plan", "docs/plans/<slug>.md", "changes"),
	"new adr":    documentHelp("adr", "docs/decisions/<slug>.md", "adr"),
	"new topic": "Usage: awf new topic <id> <pattern>...\n\n" +
		"Creates docs/topics/<id>.md. Use slash-separated slugs for a nested ID. Omit .md.\n" +
		slugRules + reservedNames + documentRules + topicRules +
		"\nExample: awf new topic backend/parser 'src/parser/**'\nSee awf docs topics and awf docs knowledge.\n",
	"effort": effortHelp,
	"effort list": "Usage: awf effort list\n\n" + effortRoot + listDetails +
		"\nExample: awf effort list\n",
	"effort show": "Usage: awf effort show <slug>\n\n" + effortRoot + slugRules + showDetails +
		"\nExample: awf effort show parser\n",
	"effort finish": "Usage: awf effort finish <slug>\n\n" + effortRoot + slugRules + finishDetails +
		"\nExample: awf effort finish parser\n",
	"effort worktree":     worktreeHelp,
	"effort worktree add": worktreeHelp,
}

const globalHelp = `Usage: awf <command> [arguments]

Repository
  init       Install AWF in the current repository
  render     Refresh generated files
  check      Validate documentation and generated files

Knowledge
  resolve    Find topics applicable to repository paths
  docs       Browse embedded guides

Workflow
  new        Create an effort or document starter
  effort     List, show, or archive efforts and create worktrees

  version    Print the AWF version (also --version)

Run repository commands from the repository root.
Use awf help <command> or append --help to a command, including subcommands.
Example: awf help new topic
`

const initHelp = `Usage: awf init

Install the same fixed files as awf render. You can run init again.
Agent instructions remain author-owned. No project descriptor is created.
Read awf docs integration before adopting AWF or awf docs migrate for an older installation.
` + renderRules + "\nExample: awf init\n"

const renderHelp = `Usage: awf render

Refresh the fixed generated files. Report retired AWF markers without deleting files.
The general marker scan skips ignored paths. See awf docs integration for ownership and updates.
` + renderRules + "\nExample: awf render && awf check\n"

const renderRules = `Run from the repository root. AWF refuses unmarked files except .awf/VERSION,
which it can replace without a marker. Move any unrelated content out of that file first.
If a write fails, stderr lists any files already updated.
`

const checkHelp = `Usage: awf check

From the repository root, validate the docs/ knowledge bundle, topic selectors,
decision_status and status pairs under docs/decisions/, and generated files.
Unmanaged AWF markers fail the check. The general marker scan skips ignored paths.

  exit 0  Clean check. The report goes to stdout.
  exit 1  Findings on stdout, or an incomplete check or output failure on stderr.
  exit 2  Invalid usage on stderr.

Example: awf check
See awf docs knowledge for bundle rules and awf docs integration for CI setup.
`

const resolveHelp = `Usage: awf resolve [<path>...]

Run from the repository root. Without paths, report globals only. Otherwise
report globals first, then each path in argument order, including duplicates.
A path with no specific topic prints none and still succeeds.

Use repository-relative paths. They need not exist. Separators are normalized.
The root (.), absolute paths and paths escaping the repository are invalid.
Unknown option-like arguments are usage errors. Use ./-name for a literal -name.

Path labels use quoted Go-style escaping. Read each source once using the
numbered references at the end. Numbers follow first use, globals first, and
apply only to this response. Each string description appears below its source
with whitespace collapsed to single spaces. Missing descriptions are omitted.

Example: awf resolve src/parser.go docs/guide.md
See awf docs topics for authoring and maintenance.
`

var docsSynopsis = "awf docs [" + strings.Join(awfdocs.Names(), "|") + "]"

func docsHelp() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Usage: %s\n\nPrint the embedded overview or one guide to stdout, even outside a repository.\n\n", docsSynopsis)
	for _, guide := range awfdocs.Guides() {
		fmt.Fprintf(&b, "  %-12s %s\n", guide.Name, guide.Summary)
	}
	b.WriteString("\nExample: awf docs integration\n")
	return b.String()
}

const slugRules = `Start each slug with an ASCII letter or digit. Continue with ASCII letters,
digits, hyphens or underscores.
`

const reservedNames = `Plan, ADR and topic basenames cannot be index or log (case-insensitive).
`

const documentRules = `Run from the repository root in the current checkout. Creation never replaces
an existing destination and prints the created path. The placeholder description
fails awf check until you replace it.
`

const topicRules = `
Quote glob patterns. Selectors are stored as supplied and are repository-relative.
* matches within a path component. ** matches across directories.
Use '**' alone for a global topic. You cannot combine it with other selectors.
Use './**' to match every queried path.
The repository root (.) cannot match a query. Prefix a literal dash with ./ as in ./-name.
`

const newHelp = `Usage: awf new <artifact> [arguments]

  effort <slug>            Create local memory in the primary checkout
  intent <slug>            Create docs/changes/<slug>/intent.md
  spec <slug>              Create docs/changes/<slug>/spec.md
  plan <slug>              Create docs/plans/<slug>.md
  adr <slug>               Create docs/decisions/<slug>.md with pending/draft metadata
  topic <id> <pattern>...  Create docs/topics/<id>.md with the supplied selectors

` + slugRules + reservedNames + `Topic IDs may contain slash-separated slugs. Omit .md.

Tracked documents
` + documentRules + topicRules + `
Example: awf new topic parser 'src/parser/**'
Use awf help new <artifact> for details.
See awf docs changes, awf docs adr, awf docs effort, awf docs topics and awf docs knowledge.
`

func documentHelp(kind, path, guide string) string {
	text := "Usage: awf new " + kind + " <slug>\n\nCreates " + path + ".\n" + slugRules
	if kind == "plan" || kind == "adr" {
		text += reservedNames
	}
	if kind == "adr" {
		text += "The initial decision_status is pending and status is draft.\n"
	}
	return text + documentRules + "\nExample: awf new " + kind + " parser\nSee awf docs " + guide + " and awf docs knowledge.\n"
}

const effortRoot = `Run from the repository root. With Git, efforts use the primary checkout's
.awf/efforts even from a linked worktree. Without Git, memory stays local.
`

const listDetails = `list prints one active slug per line in sorted order. An empty list prints nothing.
`

var showDetails = fmt.Sprintf(`show prints the memory path, a blank line and the raw contents. When memory
exceeds %d lines or %d bytes it also warns on stderr and still exits 0.
`, effortfs.MemoryLineLimit, effortfs.MemoryByteLimit)

const finishDetails = `finish moves the whole effort to .awf/effort-archive/<slug> and prints its path.
It never replaces an existing archive. The slug stays reserved.
`

var effortHelp = `Usage: awf effort <command>

  list           List active efforts
  show <slug>    Read an effort's memory
  finish <slug>  Archive an effort
  worktree add <effort-slug> [--suffix <suffix>]
                 Create a default or suffixed implementation worktree

Create memory with awf new effort <slug>.
` + effortRoot + listDetails + showDetails + finishDetails + `
Example: awf effort show parser
Use awf effort worktree add --help for checkout and branch naming.
See awf docs effort for shared memory and checkout conventions.
`

const worktreeHelp = `Usage: awf effort worktree add <effort-slug> [--suffix <suffix>]

Run from a Git checkout root with an active effort. Git creates
.awf/worktrees/<effort-slug>.<default-or-suffix> on branch
awf/<effort-slug>/<default-or-suffix> from the primary checkout's committed HEAD.
Uncommitted and ignored files are not copied.

Each slug and suffix starts with an ASCII letter or number, followed by ASCII
letters, digits, hyphens or underscores. Omit --suffix for default, which is reserved.
Existing paths and conflicting branches are refused. The command prints the
absolute checkout path, branch and shared memory path.
After a Git failure, clear Git location overrides such as GIT_DIR and inspect
git worktree list and git branch in the selected checkout before retrying.
Use native Git for synchronization, integration and cleanup.

Example: awf effort worktree add parser --suffix tests
See awf docs effort for shared memory and checkout conventions.
`

const versionHelp = `Usage: awf version

Print the embedded AWF release version to stdout.

Example: awf --version
`
