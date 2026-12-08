# Authoring agent guidance

Edit `AGENTS.md` directly. It is the repository's author-owned entrypoint, not an AWF output, and AWF requires no particular layout. Apply `agentic-artifact-design` (including its guidance defaults and review checkpoint for behavior-changing edits) together with this guide when adopting AWF or editing repository-wide instructions.

Give an agent enough orientation and genuinely global direction to choose the right next action. Keep detailed workflows in skills, subsystem knowledge in topics, and shared engineering principles in their own canonical source.

## Choose what belongs

- **Orientation:** Present-tense summary of what the project does, key stack/module identity, maturity, and audience where they affect work, plus responsibility beyond the immediate edit when expected.
- **Global rules and commands:** Keep only genuinely global requirements, distinguishing hard rules, defaults, and options with their conditions. List essential build, test, and maintenance commands and key canonical pointers, noting non-obvious runner distinctions.
- **Active AWF routing:** Route to AWF in one active sentence—instruct agents to run `./awf resolve` for the paths they work on at the start of work, read every returned topic, and load applicable `awf-*` skills (or `./awf docs <page>` when native skills are unavailable), naming `awf-completion` for every change to tracked files—the one skill to name, because it owns verification and commits on every change and is the one skipped on small fixes. Do not copy the skill catalog or other triggers into `AGENTS.md`; skill descriptions own selection cues. Point to `awf docs knowledge` when authoring under `docs/`.

## Illustrative guide

Headings are optional; adapt to the repository:

```markdown
# Project guidance

This repository builds a Go CLI for local dataset inspection. Own both the
requested change and the project's ongoing correctness and maintainability.

Preserve the documented data format. Use Conventional Commits.

This repository uses the AWF workflow skills (or `./awf docs <page>` when native
skills are unavailable): at the start of work, run `./awf resolve` for the paths
you work on and read every returned topic; load applicable `awf-*` skills as work
enters their scope—including `awf-completion` for every change to tracked files,
even small fixes. When authoring Markdown under `docs/`, follow `./awf docs knowledge`.

## Commands

- `go test ./...`: run tests.
- `go build ./...`: build packages.
- `./awf render && ./awf check`: refresh fixed AWF outputs and check them plus the knowledge bundle.

## References

- `README.md`: public usage and development entrypoints.
- `docs/topics/`: current path-routed project knowledge.
```

## Optional Claude support

If Claude Code should read the same repository instructions, create an author-owned `CLAUDE.md` containing:

```text
@AGENTS.md
```

Preserve Claude-specific instructions alongside that import when needed. Neither file is created, replaced, or validated by AWF. See `awf docs migrate` before transitioning previously generated agent guides.
