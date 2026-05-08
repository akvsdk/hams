# Quality Guidelines

> Code quality standards for backend development.

---

## Overview

<!--
Document your project's quality standards here.

Questions to answer:
- What patterns are forbidden?
- What linting rules do you enforce?
- What are your testing requirements?
- What code review standards apply?
-->

(To be filled by the team)

---

## Forbidden Patterns

<!-- Patterns that should never be used and why -->

(To be filled by the team)

---

## Required Patterns

<!-- Patterns that must always be used -->

### Scenario: Local Go Harness Runtime CLI

#### 1. Scope / Trigger

- Trigger: implementing or changing the Go `harness` CLI, `.harness/` file protocol, runtime records, or validation behavior.
- Runtime code must execute `.harness/` rules; it must not become a Trellis workflow implementation.

#### 2. Signatures

Required MVP commands:

```bash
harness init
harness task create --goal <goal> --workdir <path> [--backend-role <role>]
harness attempt append --task <task-id> --summary <summary> --status <succeeded|failed|blocked|running>
harness judge append --task <task-id> --attempt <attempt-id> --rubric <rubric-id> --score <score> --rationale <text> --confidence <value> --judge-role <role>
harness reflection append --task <task-id> --failure-mode <mode> --evidence <text> --lesson <text> --recommended-fix <text> --scope <scope>
harness policy append --artifact <prompt|skill|workflow|routing|schema> --path <path> --expected-gain <text> --sandbox-result <text> --evidence-ref <attempt|judgment|reflection|lesson|doc>:<path> [--evidence-ref ...] [--status <candidate|rejected|promoted|rolled_back>]
harness policy review --candidate <candidate-id> [--reviewer <role-or-name>] [--notes <text>]
harness policy decide --snapshot <snapshot-id> --decision <promote|reject|no_op> --rationale <text> [--decider <role-or-name>]
harness context build --task <task-id>
harness validate
```

Required Go entrypoints:

```go
runtime.New(root string) *runtime.Runtime
(*runtime.Runtime).InitWorkspace() error
(*runtime.Runtime).CreateTask(runtime.CreateTaskOptions) (runtime.TaskSpec, error)
(*runtime.Runtime).AppendAttempt(runtime.AppendAttemptOptions) (runtime.AttemptRecord, error)
(*runtime.Runtime).AppendJudgment(runtime.AppendJudgmentOptions) (runtime.JudgmentRecord, error)
(*runtime.Runtime).AppendReflection(runtime.AppendReflectionOptions) (runtime.ReflectionNote, error)
(*runtime.Runtime).AppendPolicyCandidate(runtime.AppendPolicyCandidateOptions) (runtime.PolicyCandidate, error)
(*runtime.Runtime).AppendPolicyReviewSnapshot(runtime.AppendPolicyReviewSnapshotOptions) (runtime.PolicyReviewSnapshot, error)
(*runtime.Runtime).AppendPolicyGateDecision(runtime.AppendPolicyGateDecisionOptions) (runtime.PolicyGateDecision, error)
(*runtime.Runtime).BuildContextPack(runtime.BuildContextPackOptions) (runtime.ContextPack, error)
(*runtime.Runtime).Validate() runtime.ValidationReport
```

#### 3. Contracts

- Workspace root: `.harness/`.
- Task manifest: `.harness/state/manifests/tasks.jsonl`, append-only, one `TaskSpec` JSON object per line.
- Attempt records: `.harness/raw/runs/<task-id>/<attempt-id>.json`, one immutable JSON object per file.
- Judgment records: `.harness/raw/runs/<task-id>/judgments/<judgment-id>.json`, one immutable JSON object per file.
- Reflection manifest: `.harness/state/manifests/reflections.jsonl`, append-only, one `ReflectionNote` JSON object per line.
- Reflection lesson page: `.harness/wiki/lessons/<reflection-id>.md`.
- Policy manifest: `.harness/state/manifests/policies.jsonl`, append-only, one `PolicyCandidate` JSON object per line.
- Policy detail page: `.harness/archive/policies/<candidate-id>.md`.
- Policy review manifest: `.harness/state/manifests/policy_reviews.jsonl`, append-only, one `PolicyReviewSnapshot` JSON object per line.
- Policy review page: `.harness/archive/policies/reviews/<snapshot-id>.md`.
- Policy decision manifest: `.harness/state/manifests/policy_decisions.jsonl`, append-only, one `PolicyGateDecision` JSON object per line.
- Policy decision page: `.harness/archive/policies/decisions/<decision-id>.md`.
- Context pack file: `.harness/state/context-packs/<task-id>.json`, one reviewable `ContextPack` JSON object per task.
- `TaskSpec` required fields: `task_id`, `goal`, `constraints`, `workdir`, `backend_role`, `created_at`.
- `AttemptRecord` required fields: `attempt_id`, `task_id`, `status`, `inputs`, `outputs`, `files_changed`, `tests`, `cost`, `latency`, `created_at`.
- `JudgmentRecord` required fields: `judgment_id`, `task_id`, `attempt_id`, `object_id`, `rubric_id`, `score`, `rationale`, `confidence`, `judge_role`, `created_at`.
- `ReflectionNote` required fields: `reflection_id`, `task_id`, `failure_mode`, `evidence`, `lesson`, `recommended_fix`, `scope`, `lesson_path`, `created_at`.
- `EvidenceRef` required fields: `kind`, `path`.
- `PolicyCandidate` required fields: `candidate_id`, `changed_artifact`, `expected_gain`, `sandbox_result`, `gate_status`, `evidence_refs`, `detail_path`, `created_at`.
- `PolicyReviewSnapshot` required fields: `snapshot_id`, `candidate_id`, `changed_artifact`, `expected_gain`, `sandbox_result`, `gate_status`, `evidence_refs`, `reviewer`, `notes`, `snapshot_path`, `created_at`.
- `PolicyGateDecision` required fields: `decision_id`, `snapshot_id`, `candidate_id`, `decision`, `rationale`, `decider`, `decision_path`, `created_at`.
- `ContextPack` required fields: `context_pack_id`, `context_pack_path`, `consumer_hint`, `task`, `sources`, `prompt`, `created_at`.
- `ContextSource` required fields: `kind`, `path`, `summary`, `content`.
- Valid attempt statuses: `succeeded`, `failed`, `blocked`, `running`.
- In the current MVP slice, `JudgmentRecord.object_id` must match `attempt_id`.
- In the current MVP slice, `PolicyCandidate.changed_artifact` must use `<kind>:<repo-relative-path>` and `kind` must be one of `prompt`, `skill`, `workflow`, `routing`, `schema`.
- In the current MVP slice, every `PolicyCandidate` must include at least one `EvidenceRef`.
- `EvidenceRef.kind` must be one of `attempt`, `judgment`, `reflection`, `lesson`, `doc`.
- In the current MVP slice, `PolicyGateDecision.decision` must be one of `promote`, `reject`, `no_op`.
- In the current MVP slice, `PolicyGateDecision` records the gate result only; it must not mutate candidate status, copy stable files, or execute rollback.
- In the current MVP slice, `ContextPack.consumer_hint` targets Codex, Claude, and `codeagent-wrapper`, but `context build` must not run any backend.
- In the current MVP slice, stable skills are inert unless `BuildContextPack` explicitly includes a `.harness/skills/stable` file as a `ContextSource` with `kind=skill`.
- In the current MVP slice, context sources must stay under `.harness/wiki`, `.harness/schema`, `.harness/skills/stable`, or `.harness/state/manifests`.

#### 4. Validation & Error Matrix

| Condition | Expected error behavior |
|---|---|
| Required `.harness/` directory missing | `validate` reports the missing directory. |
| `tasks.jsonl` cannot be opened or parsed | `validate` reports manifest path and line/parse error. |
| `TaskSpec` misses required fields | `validate` reports all missing fields on that line. |
| Attempt JSON is malformed | `validate` reports the attempt file path. |
| Attempt misses required fields | `validate` reports all missing fields for that file. |
| Attempt references unknown task | `validate` reports the dangling task reference. |
| Judgment references unknown task or attempt | `validate` reports the dangling reference path. |
| Judgment `object_id` differs from `attempt_id` | `validate` reports the mismatch. |
| Reflection JSON misses required fields | `validate` reports the missing fields and manifest line. |
| Reflection lesson page is missing | `validate` reports the expected `lesson_path`. |
| Policy candidate JSON misses required fields | `validate` reports the missing fields and manifest line. |
| Policy candidate uses invalid `gate_status` or illegal artifact path | `validate` reports the exact field rule violation. |
| Policy candidate evidence ref has invalid kind/path or missing target | `validate` reports the exact evidence ref violation. |
| Policy detail page is missing | `validate` reports the expected `detail_path`. |
| Policy review snapshot references missing candidate or has drifted fields | `validate` reports the candidate reference or exact drift category. |
| Policy review snapshot page is missing | `validate` reports the expected `snapshot_path`. |
| Policy gate decision references missing review snapshot or mismatched candidate | `validate` reports the snapshot reference or candidate mismatch. |
| Policy gate decision uses invalid decision or is missing its page | `validate` reports the decision rule violation or expected `decision_path`. |
| Context pack references missing task | `validate` reports the dangling task reference. |
| Context pack source file is missing | `validate` reports the missing source path. |
| Context pack source kind/path do not match allowed `.harness/` root | `validate` reports the exact source boundary violation. |
| `harness context build` receives an unknown task | Command returns an actionable `unknown task` error and writes no backend attempt. |
| Runtime code references `.trellis/scripts` | Reject the change; Trellis is not a runtime dependency. |

#### 5. Good/Base/Bad Cases

- Good: `harness init`, create a task, append an attempt, append a judgment, append a reflection, then `harness validate` passes.
- Good: `harness init`, append a policy candidate with evidence refs, then `harness validate` still passes.
- Good: append a policy review snapshot for an existing candidate, then `harness validate` still passes.
- Good: append a policy gate decision for an existing review snapshot, then `harness validate` still passes.
- Good: create a task, add matching wiki/schema/stable skill files, run `harness context build --task <task-id>`, then `harness validate` still passes.
- Base: `harness init` alone creates required directories and an empty task manifest.
- Bad: manually create an attempt for a missing task; `harness validate` must fail with an unknown task reference.
- Bad: manually create a context pack pointing at a missing wiki page; `harness validate` must fail with a context pack source error.

#### 6. Tests Required

- Unit test workspace initialization in a temp directory.
- Unit test `TaskSpec` append into `tasks.jsonl`.
- Unit test `AttemptRecord` creation under `raw/runs/<task-id>/`.
- Unit test `JudgmentRecord` creation under `raw/runs/<task-id>/judgments/`.
- Unit test `ReflectionNote` JSON append plus Markdown lesson creation.
- Unit test `PolicyCandidate` JSON append plus Markdown detail page creation.
- Unit test `PolicyReviewSnapshot` JSON append plus Markdown page creation.
- Unit test `PolicyGateDecision` JSON append plus Markdown page creation.
- Unit test `ContextPack` generation from a `TaskSpec`, including selected wiki/schema/skill sources.
- Unit test `ContextPack` rejects unknown tasks.
- Unit test validation failures for missing context pack source refs.
- Unit test validation failures for invalid tasks and dangling attempts.
- Unit test validation failures for dangling judgments and incomplete reflections.
- Unit test validation failures for incomplete or invalid policy candidates.
- Unit test validation failures for missing or invalid policy evidence refs.
- Unit test validation failures for missing or drifted policy review snapshots.
- Unit test validation failures for missing or invalid policy gate decisions.
- CLI smoke test covering init -> task create -> attempt append -> judge append -> reflection append -> policy append -> policy review -> validate.
- CLI smoke test should include policy decide before validate when policy review is in scope.
- CLI smoke test should include `context build` when context packs are in scope.
- Tests must not mutate the real repository `.harness/` workspace.

#### 7. Wrong vs Correct

##### Wrong

```go
// Runtime code delegates validation to Trellis scripts.
exec.Command("python3", ".trellis/scripts/task.py", "validate")
```

##### Correct

```go
report := runtime.New(".").Validate()
if !report.OK {
    // Return actionable validation errors from the Harness runtime itself.
}
```

##### Wrong

```go
// Treating every stable skill as active just because it exists on disk.
skills, _ := filepath.Glob(".harness/skills/stable/*.md")
```

##### Correct

```go
pack, err := runtime.New(".").BuildContextPack(runtime.BuildContextPackOptions{TaskID: taskID})
// Only pack.Sources entries with kind == "skill" are loaded for this attempt input.
_ = pack
_ = err
```

---

## Testing Requirements

<!-- What level of testing is expected -->

- Go runtime changes must pass `go test ./...`.
- CLI changes must include at least one temp-directory smoke test when user-visible command behavior changes.
- File protocol changes must include failure-case tests, not only happy-path tests.

---

## Code Review Checklist

<!-- What reviewers should check -->

- Does runtime code avoid `.trellis/` imports and shell-outs?
- Are `.harness/` paths explicit, deterministic, and covered by tests?
- Are record structs aligned with `.harness/wiki/contracts/core-records.md`?
- Do judgment/reflection records maintain stable links to task/attempt and lesson page paths?
- Do policy candidate records maintain stable links to archive detail pages and preserve the candidate/stable boundary?
- Do policy candidate evidence refs point to real repo-local artifacts and preserve provenance needed for future gates?
- Do policy review snapshots freeze candidate review inputs without performing promote/reject gate logic?
- Do policy gate decisions record promote/reject/no_op without mutating candidate status or stable artifacts?
- Do validation errors name the bad path or record field?
- Are Chinese comments helpful for non-obvious Go/runtime boundaries without restating obvious assignments?
