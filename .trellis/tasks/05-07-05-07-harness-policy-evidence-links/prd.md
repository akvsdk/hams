# Add Evidence Links To Policy Candidates

## Goal

Extend the repo-local Go Harness runtime so each `PolicyCandidate` can carry structured, validated evidence references to prior runtime artifacts. This slice should make candidate review inputs executable and auditable without introducing promotion gates, leaderboard logic, external databases, or remote orchestration.

## What I already know

* The current runtime already persists `TaskSpec`, `AttemptRecord`, `JudgmentRecord`, `ReflectionNote`, and `PolicyCandidate`.
* `PolicyCandidate` currently stores `changed_artifact`, `expected_gain`, `sandbox_result`, `gate_status`, and a Markdown detail page, but no structured provenance links.
* The roadmap expects Iteration 2 to compare new strategies against baselines; without stable evidence references, future gate and leaderboard logic would need ad hoc backtracking.
* `.harness/` remains the repo-local runtime authority; `.trellis/` remains development workflow only.
* The project continues to prefer Go standard library patterns, deterministic file writes, and useful Chinese comments around non-obvious runtime boundaries.

## Problem Definition

The runtime can now record a policy candidate, but it still cannot say in a machine-readable way:

1. which attempt / judgment / reflection / lesson page justified the candidate,
2. whether those evidence links still exist,
3. whether the linked evidence stays inside the repo-local Harness boundary.

Without this slice, `PolicyCandidate` is reviewable by humans but still weak as an automation input for future gates.

## Proposed MVP Slice

Add structured evidence references to `PolicyCandidate`, plus CLI and validation support.

### Candidate CLI

```bash
harness policy append \
  --artifact <prompt|skill|workflow|routing|schema> \
  --path <path> \
  --expected-gain <text> \
  --sandbox-result <text> \
  --evidence-ref <attempt|judgment|reflection|lesson|doc>:<repo-relative-path> \
  [--evidence-ref ...] \
  [--status <candidate|rejected|promoted|rolled_back>]
```

### Candidate File Outputs

* Structured candidate manifest remains `.harness/state/manifests/policies.jsonl`.
* Candidate detail page remains `.harness/archive/policies/<candidate-id>.md`.
* Each candidate now also stores a stable `evidence_refs` list inside the JSON record and renders the same list in Markdown.

## Requirements

### R1. Runtime Boundary

* Runtime code must continue to operate only on `.harness/` and repo-local paths.
* No dependency on `.trellis/scripts`, remote services, or external databases.

### R2. EvidenceRef Contract

* Introduce a structured `EvidenceRef` contract with at least:
  * `kind`
  * `path`
* Allowed evidence kinds for this slice:
  * `attempt`
  * `judgment`
  * `reflection`
  * `lesson`
  * `doc`
* `path` must stay repo-relative and must not escape the repository root.

### R3. PolicyCandidate Contract

* Add `evidence_refs` to `PolicyCandidate`.
* `policy append` must accept repeated `--evidence-ref` flags.
* This slice requires at least one evidence ref for every new `PolicyCandidate`.

### R4. Validation

* `harness validate` must reject:
  * missing `evidence_refs`,
  * invalid evidence-ref syntax,
  * unsupported evidence kinds,
  * evidence paths that escape the repo,
  * evidence paths that do not exist,
  * evidence kinds whose path shape clearly mismatches the expected runtime area.
* Validation should still accumulate actionable errors in one run.

### R5. Markdown View

* Candidate detail pages must render the evidence list explicitly so humans and machines see the same review basis.

### R6. Tests

* Add unit tests for successful candidate append with multiple evidence refs.
* Add validation tests for missing or invalid evidence refs.
* Update CLI smoke tests accordingly.
* Tests must use temporary directories only.

### R7. Docs

* Update `.harness/wiki/contracts/core-records.md` with the new `EvidenceRef` contract and `PolicyCandidate.evidence_refs`.
* Update the local CLI runbook.
* Update `.trellis/spec/` if this slice establishes reusable runtime conventions.

## Acceptance Criteria

* [x] A developer can append a `PolicyCandidate` with one or more structured evidence refs.
* [x] Candidate Markdown detail pages render the same evidence refs.
* [x] `harness validate` rejects broken or missing evidence refs.
* [x] Tests cover both success and failure cases.
* [x] Docs explain the new provenance protocol.

## Definition of Done

* Go tests pass.
* `harness validate` passes on the repo workspace.
* Runtime remains repo-local and `.trellis/`-independent.
* Work is committed before `trellis:finish-work`.

## Out of Scope

* Promotion gate automation.
* Leaderboard generation.
* Rollback execution.
* Real sandbox runners.
* SQLite indexing.
* Cloudflare or any remote state.

## Open Questions

* None.

## Technical Notes

* Existing runtime code lives in `cmd/harness/` and `internal/runtime/`.
* Existing candidate contract lives in `.harness/wiki/contracts/core-records.md`.
* Existing candidate runbook lives in `.harness/wiki/runbooks/local-harness-cli.md`.
* Metrics context: `.harness/wiki/metrics/index.md`.
