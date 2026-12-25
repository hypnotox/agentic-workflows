---
type: Project Topic
title: Development and assurance
description: Checkout-source commands and verification boundaries for maintained AWF behavior.
paths:
  - 'x'
  - 'go.mod'
  - 'go.sum'
  - '.github/workflows/ci.yml'
  - '**/*_test.go'
  - 'internal/testgit/**'
---

# Development and assurance

`x` is the checkout-source runner: `./x gate` checks Go formatting, then runs `go test ./...` and `go build ./...`, and the AWF subcommands run `go run ./cmd/awf`. CI's `gate` job runs `./x gate` and `./x check` and fails if `./x render` changes tracked files; pushes to `main` also run the tests and check on macOS arm64.

Assurance is the Go test suite alongside each owning package, with no selectors, timing systems, or policy checkers. Tests pin observable contracts—status, routing meaning, collision preservation, ownership, opacity—rather than exact explanatory wording or heading counts.

Use `testgit.New(t)` for tests that create Git repositories. It clears inherited Git settings for the lifetime of the test so an exported repository or index path cannot redirect fixture writes into the caller's checkout.
