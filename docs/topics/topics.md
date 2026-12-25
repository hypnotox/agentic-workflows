---
type: Project Topic
title: Topic routing
description: Topic source loading, selector semantics, resolve output, and create-only topic ownership.
paths:
  - 'cmd/awf/**'
  - 'docs/topics/**'
  - 'internal/artifactfs/**'
  - 'internal/projector/source.go'
  - 'internal/projector/resolve.go'
  - 'internal/frontmatter/**'
  - 'internal/pathglob/**'
  - 'internal/docs/topics.md'
---

# Topic routing

Topic loading uses the [shared directory checks](projection.md) for `docs/topics/` and the parents of retired source locations before inspecting them.

Each non-reserved `docs/topics/**/*.md` file is one authoritative topic. `index.md` and `log.md` are excluded case-insensitively at every depth, using `internal/knowledge.IsReserved`; they never require selectors. `projector.TopicID` strips the case-insensitive `.md` extension from the path relative to `docs/topics/`. If two files share an ID (for example, `area.md` and `area.MD`), `LoadTopics` rejects the duplicate and names both source paths. `new topic` checks the destination directory for that same ID before creating a starter.

The required `paths` frontmatter contains one or more positive repository-relative patterns; other fields are ignored by routing, `description` is only reported by `resolve`, and the Markdown body is opaque. `check` separately validates the shared knowledge contract described by `awf docs knowledge`; neither type nor description changes routing. Other Markdown under `docs/` is not topic input, and there is no fallback to `.awf/topics/`.

`*` matches within one path component and `**` matches across directories. The exact sole selector `paths: ['**']` additionally declares an explicit global topic. A standalone `**` is invalid in a mixed or duplicate list. Patterns such as `*`, `./**`, `src/**`, and `**/*.go` remain ordinary selectors. Patterns have no negation or priority. Multiple topics may match the same path, with no hierarchy or exclusive owner.

Selectors that normalize to the repository root, such as `.` or `src/..`, are invalid because no path query can match them. YAML null entries are invalid at any position. Quote `'null'` or `'~'` to match those names literally. Unquoted numbers and booleans such as `001` and `TRUE` retain their spelling.

`internal/projector.TopicsPath` owns the topic directory used by direct loading and creation. `LoadTopics` requires neither a project descriptor nor a generated version record. It reports a manual migration diagnostic for retired `.awf/project.md`, `.awf/agents-doc.yaml`, `.awf/parts/agents-doc/`, or `.awf/topics/` locations rather than silently omitting their guidance. `internal/projector.NormalizeTopicPatterns` is the shared validation and matching-normalization contract used by source loading and `internal/artifactfs` topic creation. Creation serializes the authored selector spelling, so `./**` retains its ordinary non-global meaning even though its normalized matching form is `**`. Nested topic IDs are constrained beneath `docs/topics`, omit `.md`, and cannot end in reserved index/log basenames. Selectors remain relative to the repository root, not to the topic directory.

Bare `resolve` returns explicit globals only and omits the paths section. `resolve <path>...` validates every lexical repository-relative argument, normalizes it for matching, and still retains each supplied argument position in output, including repeated or normalization-equivalent paths. The report keeps globals separate, lists non-global matches or `none` for each argument in argument order, and uses response-local numbered source references with one footer entry per topic ID. Each footer entry is followed by the topic's description on its own line, aligned under the reference text and collapsed to one line; `LoadTopics` carries a string description without validating it, so a missing or non-string description omits the line rather than failing `resolve`, and `check` reports it. Topic IDs are sorted within each match group; reference numbers are assigned by first use, globals first and then arguments. Unsupported option-like arguments are usage errors, not paths.

Resolve arguments normalize separators, refuse absolute or escaping paths, and do not require targets to exist. Pass literal leading dashes as `./-name` to both `resolve` and `new topic`. The CLI interprets help flags before operands and rejects unknown options. YAML selectors can still start with a dash.

Resolve finds routing gaps and overlap for caller-chosen paths. It does not discover paths, judge documentation quality, or fail for gaps. The embedded `docs topics` page owns adopter authoring, routing-output interpretation, coverage limits, and maintenance procedures. The generated topic skills derive their substantive bodies from that same Markdown.
