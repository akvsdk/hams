# Add Policy Candidate Records To Harness Runtime

## Goal

Extend the repo-local Go Harness runtime with an executable `PolicyCandidate` record slice. This slice should let Harness persist candidate prompt/skill/workflow/routing/schema changes as machine-readable local artifacts, while keeping the implementation repo-local, file-based, deterministic, and independent from Trellis runtime, Cloudflare, SQLite indexing, wrapper execution, promotion gates, or orchestrator concerns.

## What I already know

* The current Go runtime already supports `harness init`, `task create`, `attempt append`, `judge append`, `reflection append`, and `validate`.
* `.harness/wiki/contracts/core-records.md` already defines `PolicyCandidate` at the contract level, but the runtime does not yet persist or validate it.
* `.harness/archive/policies/` already exists as the intended archive area for policy candidates and related evaluation outputs.
* `.harness/skills/candidate/` and `.harness/skills/stable/` already establish the directory split between unpromoted and promoted artifacts, but there is no runtime protocol connecting records to those areas yet.
* The project decision remains one independent `.harness/` per repo by default; a future top-level orchestrator is explicitly out of scope.
* Go remains the implementation stack, with useful Chinese comments for non-obvious logic and stable file writes.

## Problem Definition

The runtime can currently record tasks, attempts, judgments, and reflections, but it still cannot persist the next slow-loop artifact:

1. which prompt / skill / workflow / routing / schema candidate was proposed,
2. what gain the candidate expects,
3. what sandbox evidence exists so far,
4. whether the candidate is still pending, rejected, promoted, or rolled back.

Without this slice, `PolicyCandidate` remains a documentation concept rather than an executable local protocol.

## Proposed MVP Slice

Add a minimal local-first `PolicyCandidate` protocol plus CLI and validation support.

### Candidate CLI

```bash
harness policy append --artifact <prompt|skill|workflow|routing|schema> --path <path> --expected-gain <text> --sandbox-result <text> [--status <candidate|rejected|promoted|rolled_back>]
harness validate
```

### Candidate File Outputs

* Structured candidate manifest: append-only JSONL under `.harness/state/manifests/policies.jsonl`.
* Per-candidate detail page: human-readable Markdown under `.harness/archive/policies/<candidate-id>.md`.

This keeps the same dual-view pattern used by reflection:

* JSON/JSONL for runtime consumption and later automation
* Markdown for review, Git diff, and manual maintenance

## Requirements

### R1. Runtime Boundary

* Runtime code must continue to operate only on `.harness/`.
* No runtime dependency on `.trellis/scripts`, wrapper execution, remote services, or external databases.

### R2. PolicyCandidate Record

* Implement a machine-readable `PolicyCandidate` aligned with `.harness/wiki/contracts/core-records.md`.
* Required fields for this slice:
  * `candidate_id`
  * `changed_artifact`
  * `expected_gain`
  * `sandbox_result`
  * `gate_status`
* `changed_artifact` must be concrete enough to identify both artifact kind and repo-local path.
* `gate_status` must initially support: `candidate`, `rejected`, `promoted`, `rolled_back`.

### R3. Persistence Shape

* Structured records append to `.harness/state/manifests/policies.jsonl`.
* Each append also writes `.harness/archive/policies/<candidate-id>.md`.
* Markdown should summarize the same record in a reviewable format, not invent extra authority outside the structured fields.

### R4. Validation

* `harness validate` must include policy candidate checks.
* Validation must reject:
  * malformed JSONL lines,
  * missing required fields,
  * invalid `gate_status`,
  * missing Markdown detail pages referenced by the record,
  * candidate records that point outside the repo-local `.harness/` or repo workspace through obviously invalid/empty artifact paths.

### R5. Tests

* Add unit tests for successful policy append.
* Add validation tests for incomplete candidates and missing Markdown pages.
* Add a CLI smoke test that covers at least `init -> policy append -> validate`.
* Tests must use temporary directories only.

### R6. Documentation

* Update `.harness/wiki/contracts/core-records.md` with the concrete persistence shape.
* Update `.harness/wiki/runbooks/local-harness-cli.md` with the new command.
* Update `.trellis/spec/` if this slice establishes reusable runtime conventions.

## Acceptance Criteria

* [x] A developer can append a valid `PolicyCandidate`.
* [x] A `PolicyCandidate` append creates both a JSONL record and a Markdown detail page.
* [x] `harness validate` checks policy candidate records.
* [x] Validation rejects incomplete or structurally invalid policy candidate records.
* [x] Tests cover both success and failure cases.
* [x] Docs explain the local workflow.

## Definition of Done

* Go tests pass.
* `harness validate` passes on the repo workspace.
* Runtime remains repo-local and `.trellis/`-independent.
* Work is committed before `trellis:finish-work`.

## Out of Scope

* Automatic candidate promotion or rollback actions.
* Real sandbox execution or regression gates.
* Leaderboard generation.
* Global skill publication.
* SQLite FTS/BM25.
* Cloudflare or any remote state.
* Cross-project orchestrator logic.

## Open Questions

* None.

## Technical Notes

* Existing runtime code lives in `cmd/harness/` and `internal/runtime/`.
* Existing runtime contract lives in `.harness/wiki/contracts/core-records.md`.
* Existing local CLI runbook lives in `.harness/wiki/runbooks/local-harness-cli.md`.
* Roadmap source: `.harness/wiki/roadmap/mvp-roadmap.md`.
* Candidate/stable split context: `.harness/skills/index.md`.
* Archive intent: `.harness/archive/index.md` and `.harness/archive/policies/index.md`.
