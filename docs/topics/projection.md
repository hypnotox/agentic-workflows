---
type: Project Topic
title: Projection and ownership
description: Fixed generated outputs, canonical embedded guidance, ownership markers, and render/check boundaries.
paths:
  - 'internal/projector/**'
  - 'internal/repofs/**'
  - 'internal/docs/*.go'
  - 'internal/docs/overview.md'
  - 'internal/docs/integration.md'
  - 'internal/docs/migrate.md'
  - 'internal/docs/agents.md'
  - 'AGENTS.md'
  - 'CLAUDE.md'
  - '.agents/skills/**'
  - '.claude/skills/**'
  - 'awf'
  - '.awf/bootstrap.sh'
  - '.awf/.gitignore'
  - '.awf/VERSION'
---

# Projection and ownership

`internal/projector.Build` produces a fixed output set from embedded AWF content, independently of authored repository instructions and topics. `init` is a thin entrypoint to the same generation as `render`; neither creates a project descriptor or agent guide. `AGENTS.md` and optional `CLAUDE.md` are author-owned, without a required layout or a publisher special case for the Claude import.

All projected content lives in `internal/projector/templates/*.tmpl`. Go supplies runtime values and canonical workflow Markdown, executes templates, and publishes/checks outputs. The downloader template owns both the marked repository bootstrap and the release-only unmarked public launcher. Keep shell content, skill frontmatter, ignore rules, and version-record formatting in templates, not Go string literals. Ownership-marker constants in Go recognize the file contract; the templates own their emitted representation.

`internal/docs/` owns the embedded CLI guides. Its topic, effort, changes, ADR, and completion Markdown also supplies identical complete bodies for the five generated skills under `.agents/skills/` and `.claude/skills/` (`internal/docs/integration.md` owns the supported harness-to-directory mapping). Skill templates own the frontmatter, including concise selection-cue descriptions so agents can load the right skill without trigger catalogs in `AGENTS.md`; they hold no second copy of workflow instructions. The guides cite the five workflow skills as `awf-<page>` (noting `./awf docs <page>` for CLI readers) and CLI-only guides as `awf docs <page>`, telling readers to use the repository's documented runner so generated skills treat native skills as the entrypoint without depending on adopter-local copies of `internal/docs/`. `TestGuidesReferenceAvailableSkillsAndCLIPages` checks that each cited skill and CLI-only page exists.

The other fixed outputs are `.awf/.gitignore`, `awf`, `.awf/bootstrap.sh`, and `.awf/VERSION`. The version record contains the running renderer's embedded version. Its exact path is reserved AWF-owned metadata: render may replace an older or arbitrary regular value without a marker. It supplies no configuration, binary-selection pin, or command prerequisite. The bootstrap still selects the pinned binary. When that binary is not cached and a download fails, the downloader names the URL and the uncached version and exits 1, without retry or fallback.

For other outputs, a leading AWF comment establishes generated ownership. Render creates missing files or replaces regular marked destinations, refuses unmarked collisions and non-regular destinations, and writes complete files by temporary file and rename. It never deletes retired files. It reports marked files outside the fixed set; an adopter must deliberately delete them or remove their marker. This includes retired generated agent guides until their ownership transition is complete.

`internal/repofs` checks directory components below the checkout root and rejects symlinks, including links pointing inside the checkout. Use `CheckDir` for read-only inspection (missing directories are allowed) and `EnsureDir` to create missing directories. Callers own final file checks. Render inspects all output parents and retired marker locations before writing. These checks assume a stable directory layout during the operation.

The general marker scan in `unmanagedMarkedFiles` uses a fresh `go-ignore` tree for each walk. It prunes ignored directories, nested repositories with a `.git` directory or worktree-style file, authored topics, changes, plans, decisions, and opaque effort residents. The walker skips symlinks. Checking a path loads its ancestors' ignore rules lazily, so the scan never needs rules from inside a pruned directory. A walk, rule-read or file inspection failure makes the scan incomplete. Report the path and cause and stop before writing generated files.

Only the walker consults the ignore tree. It resolves a symlink to the checkout root before walking and skips symlinks inside it. Up to four readers check eligible files in parallel. The scan waits for all readers even on failure and sorts the combined findings. Discovery looks for the marker within the first 64 lines and 64 KiB, checking the line ending if the marker reaches the byte limit. Direct ownership checks use the full file because truncating an authored line could make it look like an exact marker.

Each generated file is replaced atomically. If a later write fails, `RenderResult.Changed` carries the completed paths so the CLI can report them on stderr before the caller retries.

[The integration guide](../../internal/docs/integration.md) defines ignore precedence and exclusions. Ignore rules have no effect on fixed outputs, legacy source checks, topic routing or knowledge validation. The three retired resident `.gitignore` files are still inspected directly after the walk.

`render` and `check` validate topics directly; `check` additionally validates the author-owned `docs/` bundle through `internal/knowledge`, compares generated bytes and executable class, detects missing/stale version metadata, and fails for retired marked files. Recognized retired source locations `.awf/project.md`, the v0.50 `.awf/agents-doc.yaml` descriptor and `.awf/parts/agents-doc/` overrides, and `.awf/topics/` block generation and topic loading with a manual migration route rather than silently losing guidance. The embedded migration guide (`internal/docs/migrate.md`) owns reconciliation of authored and unrendered instructions and old topic layouts; the integration guide owns the reserved version destination for new adopters. There is no project body composition, source-format parser, or old-location fallback.
