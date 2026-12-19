# AWF guide

AWF delivers fixed workflow skills and embedded adopter guides. It also routes repository paths to current topics, reports globals and per-argument matches with response-local source references, keeps optional local effort memory, creates native Git worktrees for active efforts, and creates optional intent, specification, plan, ADR, and topic starters. Git use is limited to worktree creation and effort-root discovery; only worktree creation requires Git, and other commands and memory-only use remain available without it. Agents retain synchronization, integration, removal, and branch cleanup; AWF does not own hooks, CI, repository gates, or the meaning of authored Markdown.

## Ownership

Authors edit `AGENTS.md` directly and may maintain an optional `CLAUDE.md`. AWF neither generates these files nor requires a Markdown layout. Current project knowledge belongs in `docs/topics/`, change definitions in `docs/changes/<slug>/`, plans in `docs/plans/`, and enduring decisions in `docs/decisions/`. These remain author-owned, without generated copies.

AWF generates five workflow skills under both `.agents/skills/` and `.claude/skills/`, plus its launch infrastructure; `awf docs integration` lists every fixed output, its supported harnesses, and its ownership rules. Workflow pages and both skill directories' bodies share one canonical instruction source.

Do not edit generated files as their source. Use the repository's documented AWF runner to refresh and check them; examples use `./awf`:

```sh
./awf render
./awf check
```

`init` is a first-install entrypoint to the same generation. Render replaces marked outputs, refuses unmarked collisions, and reports retired marked files without deleting them. Check validates the `docs/` knowledge bundle, topic selectors, and generated output; `awf docs integration` describes what it does not cover. Review and commit related authored and generated changes together.

## Discover guides

Load the native `awf-<page>` skill relevant to the task when available, or read `./awf docs <page>` through the CLI; both carry the same workflow text, and skill descriptions say when each applies. Reuse established guidance rather than reloading it before every action:

```text
awf docs integration  adopt AWF, update versions, connect repository automation, or repair integration
awf docs migrate      convert an older AWF installation or adapt to a changed contract
awf docs knowledge    author the OKF bundle, metadata, indexes, and logs under docs/
awf docs agents       author concise repository instructions and optional Claude support
awf docs topics       find, read, and maintain the topics that apply to the paths you work on
awf docs effort       preserve exploratory findings, resume discussions, manage worktrees and hand off
awf docs changes      settle choices and design before planning, and write intent, specification, or plan
awf docs adr          record consequential decisions and maintain their authority and lifecycle
awf docs completion   verify and commit each unit, review the result, confirm before publishing, and finish work
```

Use the completion workflow during implementation for verification and commit cadence, not only at final completion; it applies even without an effort. Small self-contained changes without worktree isolation can remain effort-free. Use `awf-effort` across stages, sessions, handoffs or implementation worktrees, and to offer to save exploratory findings that would be costly to reconstruct.

Guides are embedded in the binary and can be read before installation, without Git, repository sources, or network access. Reading them does not initialize, render, repin, or otherwise modify a repository. The workflows they describe require the [agentic-skills](https://github.com/hypnotox/agentic-skills) package for their methods; AWF does not install it. Navigate with `awf docs ...`; their canonical Markdown lives under `internal/docs/` in AWF's repository, not in an adopter checkout.

Use `awf new` for create-only starters. Tracked documents are created in the caller's checkout; effort commands share primary-checkout memory when invoked from linked Git checkouts. Documents and their relationships are optional and author-owned, not derived or synchronized by AWF. Effort contents remain opaque local state. See `awf-effort` for worktrees and continuity.
