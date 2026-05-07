# PRD: Harness Policy Gate Decision

## CoT: Problem Definition

### Core Problem

- Original request: continue Harness runtime development without sub-agents.
- Problem essence: the runtime can already record policy candidates and freeze review inputs, but it cannot persist the actual gate decision that says whether a reviewed candidate should be promoted, rejected, or left unchanged.
- Success criteria:
  - Add a `PolicyGateDecision` runtime record.
  - Add a CLI command to append decisions.
  - Persist machine-readable JSONL plus human-readable Markdown.
  - Extend validation so decisions must reference existing review snapshots.
  - Keep the slice record-only; do not mutate candidate status, move artifacts, run sandbox, or create an orchestrator.

### Constraints And Boundaries

- Hard constraints:
  - Do not use sub-agents in this conversation.
  - Runtime code must stay Go and standard-library-first.
  - Runtime code must not import or shell out to `.trellis/scripts`.
  - `.harness/` remains the runtime source of truth.
  - Policy decisions must be append-only records.
- Boundaries:
  - In scope: structs, CLI flags, JSONL/Markdown persistence, validation, docs, tests.
  - Out of scope: actual promotion/rollback, status mutation, leaderboard, sandbox execution, SQLite, top-level orchestrator.

## AoT: Algorithmic Decomposition

### Execution Sequence

| Step | Task | Verification |
|---|---|---|
| 1 | Extend runtime constants, directories, options, and structs for `PolicyGateDecision`. | Go compile. |
| 2 | Implement `AppendPolicyGateDecision` using existing snapshot lookup patterns. | Unit happy-path test. |
| 3 | Extend validation for decision manifest, allowed decision values, snapshot reference, candidate consistency, and Markdown page existence. | Failure-case unit test. |
| 4 | Add `harness policy decide` CLI command. | CLI smoke test. |
| 5 | Update `.harness/wiki` contracts/runbook and `.trellis/spec/backend` rules. | Trellis task validation and repo validate. |

### Acceptance Criteria

- [x] `harness policy decide --snapshot <snapshot-id> --decision <promote|reject|no_op> --rationale <text> [--decider <role-or-name>]` appends a decision record.
- [x] Runtime writes `.harness/state/manifests/policy_decisions.jsonl`.
- [x] Runtime writes `.harness/archive/policies/decisions/<decision-id>.md`.
- [x] Validation rejects missing snapshots, invalid decision values, candidate mismatch, and missing Markdown pages.
- [x] Existing policy candidate and review flows remain valid.
- [x] `go test ./...`, `go build -o bin/harness ./cmd/harness`, `go run ./cmd/harness validate`, and Trellis task validation pass.

## Notes

- This slice deliberately records the decision separately from candidate status. Promotion remains a future, explicit workflow step.
