# Add Policy Review Snapshots To Harness Runtime

## Goal

Add a local `PolicyReviewSnapshot` record slice to the Go Harness runtime. A snapshot should freeze the review input for one `PolicyCandidate`: candidate fields, `expected_gain`, `sandbox_result`, and validated `evidence_refs`. This gives future promotion/rejection gates a stable input artifact without implementing gate automation yet.

## What I already know

* The runtime already supports `TaskSpec`, `AttemptRecord`, `JudgmentRecord`, `ReflectionNote`, `PolicyCandidate`, and `EvidenceRef`.
* `PolicyCandidate` already requires at least one evidence ref and validates that referenced files exist inside the repo.
* Current policy records are append-only JSONL plus Markdown detail pages under `.harness/archive/policies/`.
* The next useful boundary is not promotion/rejection. It is a review input snapshot that future gates can consume deterministically.
* Runtime code must stay independent from `.trellis/scripts`, remote state, SQLite, wrappers, and orchestrator logic.

## Problem Definition

Policy candidates are now auditable, but future gates still lack a stable input artifact. If a later gate reads the live manifest directly, it risks mixing candidate state changes, evidence changes, and review-time assumptions.

This slice should create a frozen review snapshot that answers:

1. Which candidate was reviewed?
2. What candidate fields were reviewed at that moment?
3. Which evidence refs were included?
4. Where is the human-readable review input page?

## Proposed MVP Slice

Add `PolicyReviewSnapshot` with JSONL persistence, Markdown detail page, CLI append command, and validation.

### Candidate CLI

```bash
harness policy review \
  --candidate <candidate-id> \
  [--reviewer <role-or-name>] \
  [--notes <text>]
```

The command should:

* read the candidate from `.harness/state/manifests/policies.jsonl`,
* validate the candidate and evidence refs before snapshotting,
* write a structured snapshot entry,
* write a Markdown snapshot page.

### Candidate File Outputs

* Structured manifest: `.harness/state/manifests/policy_reviews.jsonl`
* Markdown page: `.harness/archive/policies/reviews/<snapshot-id>.md`

## Requirements

### R1. Runtime Boundary

* Runtime code operates only on `.harness/` and repo-local paths.
* No dependency on Trellis, wrapper execution, SQLite, remote services, or promotion automation.

### R2. PolicyReviewSnapshot Record

Required fields:

* `snapshot_id`
* `candidate_id`
* `changed_artifact`
* `expected_gain`
* `sandbox_result`
* `gate_status`
* `evidence_refs`
* `reviewer`
* `notes`
* `snapshot_path`
* `created_at`

### R3. Persistence

* Append one JSON object per line to `.harness/state/manifests/policy_reviews.jsonl`.
* Write one Markdown page under `.harness/archive/policies/reviews/<snapshot-id>.md`.
* Snapshot data should copy candidate review fields at snapshot time instead of relying on live candidate lookup for display.

### R4. Validation

`harness validate` must reject:

* malformed or incomplete review snapshot records,
* snapshot references to missing candidates,
* snapshot candidate fields that do not match the referenced candidate at validation time,
* missing snapshot Markdown pages,
* invalid or missing evidence refs in the snapshot.

### R5. Tests

* Unit test successful review snapshot append.
* Unit test validation failures for missing candidate and missing snapshot page.
* Update CLI smoke test to include `policy review`.
* Tests must use temporary directories only.

### R6. Docs

* Update core record contracts with `PolicyReviewSnapshot`.
* Update local CLI runbook.
* Update backend quality spec if this slice adds reusable runtime conventions.

## Acceptance Criteria

* [x] A developer can append a policy review snapshot for an existing candidate.
* [x] Snapshot JSON and Markdown contain the candidate fields and evidence refs.
* [x] `harness validate` checks snapshot references and snapshot page existence.
* [x] Tests cover success and failure cases.
* [x] Docs explain the local workflow.

## Definition of Done

* Go tests pass.
* `go run ./cmd/harness validate` passes on the repo workspace.
* Runtime remains repo-local and `.trellis/`-independent.
* Work is committed before finish-work.

## Out of Scope

* Promote/reject decisions.
* Leaderboard generation.
* Sandbox execution.
* Rollback execution.
* SQLite indexing.
* Cross-project orchestrator logic.

## Open Questions

* None.

## Technical Notes

* Existing runtime code: `internal/runtime/runtime.go`.
* Existing CLI: `cmd/harness/main.go`.
* Existing contracts: `.harness/wiki/contracts/core-records.md`.
* Existing runbook: `.harness/wiki/runbooks/local-harness-cli.md`.
