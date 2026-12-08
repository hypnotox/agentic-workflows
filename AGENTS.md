# Agent guide

`awf` is a public pre-1.0 Go CLI at `github.com/hypnotox/agentic-workflows` that gives adopting repositories workflow skills for coding agents and routes them to current project knowledge; the global [product topic](docs/topics/product.md) states its responsibilities and boundaries. Own both the requested change and the project's long-term health.

Keep the product direct and small: no policy engines, replacement configuration layers, or speculative abstractions. Preserve author ownership; never overwrite unmarked repository files except the reserved `.awf/VERSION` record, or automatically delete retired generated files. Keep the AWF CLI usable without services or network access once its pinned binary is available, and without Git except for worktree creation. The workflow skills require the agentic-skills package for their methods; do not restate those methods in AWF.

## Working here

Use `./x` during development: it runs the checkout source. The root `./awf` wrapper intentionally exercises the released bootstrap path and may run a different version.

This repository uses the AWF workflow skills (or `./x docs <page>` when native skills are unavailable): at the start of work, run `./x resolve` with the repository-relative paths you work on and read every returned topic; load applicable `awf-*` skills as work enters their scope—including `awf-completion` for every change to tracked files, even small fixes. When authoring Markdown under `docs/`, follow the shared contract in `./x docs knowledge`.

Use Conventional Commits with one concern per commit. Keep related implementation, tests, and documentation together. All projected content belongs in embedded template/source files, not Go string literals. Edit the owning sources and run `./x render && ./x check`; do not edit generated skills or infrastructure directly. `AGENTS.md`, optional `CLAUDE.md`, and topics are author-owned.

## Commands

- `./x test`: run the complete Go test suite.
- `./x gate`: format-check, test, and build.
- `./x render && ./x check`: refresh and check fixed outputs, validate the knowledge bundle, and check topic selectors.
- `./x resolve [<path>...]`: find applicable topics.
- `./x docs`: discover embedded workflow and adoption guides.
- `./x build`: build `bin/awf`.

## Canonical references

- `README.md`: public entrypoint and documentation index.
- `internal/docs/`: canonical adopter guides and shared workflow instructions.
- `internal/docs/migrate.md` (`./x docs migrate`): conversion of older installations.
- `docs/topics/`: path-routed current implementation knowledge.
- `docs/changes/`, `docs/plans/`, `docs/decisions/`: authored change definitions, implementation routes, and enduring decisions when useful; see `awf-changes` and `awf-adr`.
- `CHANGELOG.md`: release history.
