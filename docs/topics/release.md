---
type: Project Topic
title: Release boundary
description: Release identity, pinned bootstrap behavior, native release verification, and publishing order.
paths:
  - 'internal/projector/VERSION'
  - '.awf/VERSION'
  - '.goreleaser.yaml'
  - '.github/workflows/release.yml'
  - 'tools/native-release-test/**'
  - 'tools/release-assets/**'
  - 'internal/docs/integration.md'
  - 'CHANGELOG.md'
  - 'internal/docs/migrate.md'
---

# Release boundary

`internal/projector/VERSION` is the binary release identity and the default pin rendered into `.awf/bootstrap.sh`. The same value is rendered into `.awf/VERSION` as a drift-checked record, not configuration or a binary-selection input. Binary SemVer does not describe topic or ownership compatibility.

The embedded `internal/projector/templates/downloader.sh.tmpl` owns platform selection, archive naming, checksum verification, extraction, and the `${XDG_CACHE_HOME:-$HOME/.cache}/awf/<version>/awf` cache. It renders the marked repository bootstrap, which honors the explicit `AWF_VERSION` override and prints a binary path, and the unmarked public `awf.sh`, which fixes this release's version and executes the verified binary with forwarded arguments. `AWF_VERSION=<target> ./awf render` explicitly selects a compatible update and rewrites the committed pin through the target binary.

GitHub's tag rule requires CI's hosted `gate` status on the tagged commit, so a version tag is pushed only after that check has passed for the release commit on `main`; a local gate run or an atomic branch-and-tag push does not satisfy it.

`.github/workflows/release.yml` builds the four candidate archives and checksums once and generates `dist/awf.sh` from the same source. `tools/native-release-test/run.sh` exercises the candidate on Linux amd64 and macOS arm64 with an empty cache to cover the public launcher's first download.

Publication requires Linux success. If macOS cannot run, a read-only job checks the current attempt for an unassigned runner, no steps and GitHub's explicit hosted runner acquisition failure. Only that case permits publication without a macOS pass. The run summary and release notes then mark macOS verification inconclusive. The run may still appear failed, so check the release before retrying. Test failures, manual cancellations and ambiguous diagnostics block publication. All four archives, the checksums and the launcher must be present and are published unchanged.

Release history is in root `CHANGELOG.md`; transitions that need adopter action are also described in `internal/docs/migrate.md`.
