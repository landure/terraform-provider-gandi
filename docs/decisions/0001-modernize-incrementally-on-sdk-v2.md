# Modernize incrementally on Terraform Plugin SDK v2

## Status

Accepted

## Context

This repository is a fork of an unmaintained Terraform provider for Gandi
(module `github.com/go-gandi/terraform-provider-gandi/v2`).

Current code and tooling are dated:

- Go `1.16` in `go.mod`, with old dependencies.
- Terraform Plugin SDK v2 (`github.com/hashicorp/terraform-plugin-sdk/v2 v2.16.0`)
  and protocol v5 (`terraform-registry-manifest.json`).
- Mixed resource patterns (some `Create`/`error`, some `CreateContext`/`diag`;
  `ConfigureFunc` without diagnostics; duplicated API error handling).
- `go-gandi` is replaced with a fork:
  `replace github.com/go-gandi/go-gandi => github.com/landure/go-gandi v0.3.0`.
- CI/tooling were partially modernized (mise/prek), but provider code and
  release toolchain still need alignment.

We need to make the codebase maintainable and safe to evolve without breaking
existing Terraform state or provider behavior.

## Decision

Modernize in small, behavior-preserving steps on SDK v2 first.
Do not migrate to Terraform Plugin Framework in this effort.

Planned sequence:

1. Baseline: run tests/lint, document acceptance-test requirements, align CI.
2. Tooling/module: bump Go and dependencies in small batches; add lint config.
3. SDK v2 cleanup: standardize on context+diag handlers, `ConfigureContextFunc`,
   shared client/error helpers, and consistent schema/resource patterns.
4. Tests: add/modernize unit and acceptance coverage around touched behavior.
5. Release hygiene: align goreleaser/docs/changelog after code is stable.

Plugin Framework migration is deferred to a separate, explicitly scoped project
(potentially via `terraform-plugin-mux`) because it is a rewrite-level change
across all resources/data sources.

## Consequences

Easier:

- Lower-risk changes with existing SDK v2/resource model.
- Incremental PRs and reviews; easier bisect/revert.
- Faster path to a supported Go/tooling baseline.

Harder / trade-offs:

- SDK v2 technical debt remains until a dedicated framework migration.
- New framework-only features remain unavailable for now.
- The `go-gandi` fork replacement may constrain dependency and API cleanup;
  dependency upgrades must be validated against that fork.
