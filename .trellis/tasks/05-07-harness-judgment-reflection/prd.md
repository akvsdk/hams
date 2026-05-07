# Add Judgment And Reflection Records To Harness Runtime

## Goal

Extend the repo-local Go Harness runtime beyond task and attempt recording by adding machine-readable judgment and reflection records. This slice should make the first evaluator/learning boundary executable while keeping the system local-first, file-based, and independent from Trellis runtime, Cloudflare, SQLite indexing, wrapper execution, or orchestrator concerns.

## What I already know

* The first runtime slice already supports `harness init`, `task create`, `attempt append`, and `validate`.
* `TaskSpec` is persisted in `.harness/state/manifests/tasks.jsonl`.
* `AttemptRecord` is persisted in `.harness/raw/runs/<task-id>/<attempt-id>.json`.
* `.harness/wiki/contracts/core-records.md` already defines `JudgmentRecord` and `ReflectionNote` at the contract level, but they are not yet executable in the runtime.
* The repo decision is one independent `.harness/` per project/repo by default.
* A future top-level orchestrator may manage multiple harness repos, but it is explicitly out of scope here.
* Go remains the implementation stack, with readable structure and useful Chinese comments for non-obvious logic.

## Problem Definition

The runtime can currently record what a task was and what an attempt produced, but it still cannot record:

1. how an attempt or artifact was judged,
2. what lesson was extracted from a failure or review,
3. whether those records are structurally valid and linked to existing runtime objects.

Without this slice, `.harness/` is a recorder but not yet an evaluator/reflection loop skeleton.

## Proposed MVP Slice

Add two new runtime record types plus validation and CLI support:

* `JudgmentRecord`
* `ReflectionNote`

### Candidate CLI

```bash
harness judge append --task <task-id> --attempt <attempt-id> --rubric <rubric-id> --score <score> --rationale "<text>"
harness reflection append --task <task-id> --failure-mode <mode> --lesson "<text>" --scope <scope>
harness validate
```

### Candidate File Outputs

* Judgment: machine-readable file(s) under `.harness/raw/runs/<task-id>/` or a nearby manifest that keeps task/attempt linkage explicit.
* Reflection JSON: structured record under `.harness/` with a stable place that future automation can consume.
* Reflection Markdown: a human-readable lesson page under `.harness/wiki/lessons/` so the developer can inspect and maintain reusable lessons directly.

## Requirements

### R1. Runtime Boundary

* Runtime code must continue to operate only on `.harness/`.
* No dependency on `.trellis/scripts`, wrapper execution, or remote services.

### R2. JudgmentRecord

* Implement a machine-readable `JudgmentRecord` aligned with `.harness/wiki/contracts/core-records.md`.
* A judgment must link to an existing task and, if modeled at attempt level, to an existing attempt.
* Validation must reject dangling references and missing required fields.

### R3. ReflectionNote

* Implement a machine-readable `ReflectionNote` aligned with `.harness/wiki/contracts/core-records.md`.
* Required fields must include at least `task_id`, `failure_mode`, `lesson`, `recommended_fix`, and `scope`.
* Validation must reject incomplete records.
* Each reflection append should also materialize a paired Markdown lesson page so the same record is usable both by code and by humans.

### R4. Validation

* `harness validate` must include judgment/reflection records in its consistency checks.
* Validation should report as many actionable issues as possible in one run.

### R5. Tests

* Add unit tests for happy-path judgment/reflection creation.
* Add validation tests for missing fields and dangling references.
* Use temporary directories only.

### R6. Docs

* Update `.harness/wiki/contracts/core-records.md` with concrete persistence shape if needed.
* Update the CLI runbook with new commands.
* Update `.trellis/spec/` if this slice establishes reusable runtime conventions.

## Acceptance Criteria

* [x] A developer can append a valid `JudgmentRecord`.
* [x] A developer can append a valid `ReflectionNote` and get a paired Markdown lesson page.
* [x] `harness validate` checks both new record types.
* [x] Validation rejects dangling or incomplete judgment/reflection records.
* [x] Tests cover success and failure cases.
* [x] Docs explain the new local workflow.

## Definition of Done

* Go tests pass.
* `harness validate` passes on the repo workspace.
* Runtime remains repo-local and `.trellis/`-independent.
* Work is committed before `trellis:finish-work`.

## Out of Scope

* Real judge/meta-judge execution.
* Wrapper invocation.
* SQLite FTS/BM25.
* Cross-project orchestrator.
* Cloudflare or any remote state.

## Open Questions

* None.

## Technical Notes

* Existing runtime code lives in `cmd/harness/` and `internal/runtime/`.
* Current executable contracts live in `.harness/wiki/contracts/core-records.md`.
* Current CLI runbook lives in `.harness/wiki/runbooks/local-harness-cli.md`.
* Reflection decision: persist both structured JSON and a human-readable Markdown lesson page in this slice.
