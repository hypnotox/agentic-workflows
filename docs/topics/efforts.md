---
type: Project Topic
title: Effort memory and change documents
description: Local continuity, create-only document starters, and canonical workflow ownership.
paths:
  - 'cmd/awf/**'
  - 'internal/effortfs/**'
  - 'internal/repofs/**'
  - 'internal/artifactfs/**'
  - '.agents/skills/awf-effort/SKILL.md'
  - '.claude/skills/awf-effort/SKILL.md'
  - 'docs/changes/**'
  - 'docs/plans/**'
  - 'docs/decisions/**'
  - 'internal/docs/effort.md'
  - 'internal/docs/changes.md'
  - 'internal/docs/adr.md'
  - 'internal/docs/completion.md'
  - '.agents/skills/awf-changes/SKILL.md'
  - '.claude/skills/awf-changes/SKILL.md'
  - '.agents/skills/awf-adr/SKILL.md'
  - '.claude/skills/awf-adr/SKILL.md'
  - '.agents/skills/awf-completion/SKILL.md'
  - '.claude/skills/awf-completion/SKILL.md'
---

# Effort memory and change documents

Effort operations and tracked-document starters use the [shared directory checks](projection.md) below their respective checkout roots. Only directories with a valid slug and regular memory file count as active efforts. Listing skips other entries. Showing, archiving, and creating a worktree refuse them. Check the worktree parent before asking Git to create a checkout or branch.

`internal/effortfs` owns local continuity. An active effort is `.awf/efforts/<slug>/memory.md`; `new effort` creates it, `list` lists active efforts, `show` returns the path and raw memory and warns on stderr, without failing, when memory exceeds the line or byte limit `effortfs` owns, and `finish` archives the entire directory without replacement. The initial memory body comes from `internal/effortfs/templates/memory.md`, not Go-authored prose. Memory holds a compact checkpoint, next action and links to any supporting Markdown beside it. `effort show` leaves those links for the agent to follow. Optional `notes.md` preserves significant findings for retrospective review. Effort contents remain opaque (the size warning measures lines and bytes only), and finishing leaves tracked documents untouched.

In Git repositories, `new effort`, `effort list`, `show`, and `finish` resolve the primary checkout, including calls from linked checkouts. `effort worktree add <effort-slug> [--suffix <suffix>]` creates a native Git checkout for an active effort and returns absolute checkout and shared memory paths plus its branch. It uses the primary committed HEAD without copying local files, refuses path and branch collisions, and does not adopt existing trees. Checkouts are flat `.awf/worktrees/<effort-slug>.<component>` siblings: native removal deletes only the checkout directory, so a per-effort parent would outlive its worktrees, and the dot lies outside the slug alphabet, so names cannot collide across efforts. `awf help effort worktree add` owns the worktree naming, suffix, and creation contract. `internal/docs/effort.md` owns the worktree choice, shared-memory split, and synchronization workflow. Only worktree creation requires Git.

`effort list` prints one active slug per line and no lines for an empty list. The slug `none` is valid. Archive diagnostics identify the primary archive location even from linked checkouts.

Git calls ignore inherited location overrides such as `GIT_DIR`. When Git reports a separate administrative directory as the primary location, AWF verifies it directly for worktree creation. A subdirectory without its own repository can hold local effort memory but cannot create a worktree in the enclosing repository. A failed Git hook can leave a registered worktree and branch. Clear Git location overrides and inspect both before retrying.

`internal/artifactfs` owns create-only starters, with their embedded Markdown templates kept in `internal/artifactfs/templates`. `new intent` and `new spec` create `docs/changes/<slug>/intent.md` and `spec.md`; `new plan` creates `docs/plans/<slug>.md`; and `new adr` creates `docs/decisions/<slug>.md` with hand-maintained pending/draft decision metadata. Every concept starter includes canonical type, optional title, and required description fields; authors replace scaffold prompts, and `check` reports a description still left as its starter prompt. Plans, ADRs, and topics refuse reserved index/log basenames, while change directories may use those names. None requires another document, effort memory, or initialization. Tracked-document creation remains caller-checkout local, and topic creation remains path-routed. No tracked-document starter overwrites a destination or performs Git operations.

Document and memory starters share slug validation and exclusive file creation in `internal/repofs`. A failed write or close removes the incomplete file. Effort creation also removes its new empty directory so the slug can be retried. Cleanup errors accompany the original failure. Requests for an already archived effort point to its archive, which prevents reuse of the slug.

Document roles and the checkpoints that produce them belong to `internal/docs/changes.md` and `internal/docs/adr.md`; the effort guide owns continuity obligations, including the per-effort worktree decision and synchronization with the recorded base branch. Relationships between documents remain authored references rather than AWF-managed links. AWF checks shared knowledge metadata and location-bound ADR state pairs, but does not interpret document prose, derive artifacts, enforce stages, synchronize files, or manage document lifecycles. `internal/docs/knowledge.md` owns the shared authoring contract and `internal/docs/adr.md` the decision-state mapping; the active [knowledge-bundle decision](../decisions/knowledge-bundle-contract.md) preserves the rationale for these metadata boundaries.

Canonical workflow Markdown under `internal/docs/` owns the instructions, and each guide also supplies the identical generated skill body for `.agents/skills` and `.claude/skills`. Each guide opens with when it applies, and the skill templates' descriptions carry concise selection cues so adopters' `AGENTS.md` need not copy trigger catalogs. `effort.md` distinguishes offering to save exploratory discussions from automatically continuing work across stages, sessions, handoffs or worktrees. It covers preserving reasoning in memory or linked files, resuming and archiving discussions, and worktree synchronization. `changes.md` covers design agreement and explicit delegation, challenge/design/document review checkpoints, and intent/spec/plan roles; `adr.md` covers decision records, review, and authority; `completion.md` applies to every change to tracked files and orders execution from unit verification through document reconciliation, commits, result review, retiring working change documents and plans by default once review findings are addressed, integration and publish confirmation, retrospective, cleanup (preserving PR handoffs), and reporting.

The guides state when a checkpoint happens in the repository lifecycle and which documents result, and route execution, per-edit defaults, verification, and checkpoint reviews to the producing `agentic-skills` skill (`agentic-brainstorming`, `agentic-code-design`, `agentic-planning`, `agentic-artifact-design`, `agentic-creative-design`, `agentic-implementing`, and `agentic-reviewing`) without restating their methods, subagent role names, pass-splitting, delegation, briefing, reuse, or fallback rules. `agentic-reviewing` owns the shared review trigger and role/focus routing; `completion.md` requires a retrospective for tracked work using an effort. Command argument and output rules live in `cmd/awf` help text, which the guides point to; `TestCommandHelpCarriesContractsGuidesDelegate` guards that delegation.
