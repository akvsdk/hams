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
harness validate
```

Required Go entrypoints:

```go
runtime.New(root string) *runtime.Runtime
(*runtime.Runtime).InitWorkspace() error
(*runtime.Runtime).CreateTask(runtime.CreateTaskOptions) (runtime.TaskSpec, error)
(*runtime.Runtime).AppendAttempt(runtime.AppendAttemptOptions) (runtime.AttemptRecord, error)
(*runtime.Runtime).Validate() runtime.ValidationReport
```

#### 3. Contracts

- Workspace root: `.harness/`.
- Task manifest: `.harness/state/manifests/tasks.jsonl`, append-only, one `TaskSpec` JSON object per line.
- Attempt records: `.harness/raw/runs/<task-id>/<attempt-id>.json`, one immutable JSON object per file.
- `TaskSpec` required fields: `task_id`, `goal`, `constraints`, `workdir`, `backend_role`, `created_at`.
- `AttemptRecord` required fields: `attempt_id`, `task_id`, `status`, `inputs`, `outputs`, `files_changed`, `tests`, `cost`, `latency`, `created_at`.
- Valid attempt statuses: `succeeded`, `failed`, `blocked`, `running`.

#### 4. Validation & Error Matrix

| Condition | Expected error behavior |
|---|---|
| Required `.harness/` directory missing | `validate` reports the missing directory. |
| `tasks.jsonl` cannot be opened or parsed | `validate` reports manifest path and line/parse error. |
| `TaskSpec` misses required fields | `validate` reports all missing fields on that line. |
| Attempt JSON is malformed | `validate` reports the attempt file path. |
| Attempt misses required fields | `validate` reports all missing fields for that file. |
| Attempt references unknown task | `validate` reports the dangling task reference. |
| Runtime code references `.trellis/scripts` | Reject the change; Trellis is not a runtime dependency. |

#### 5. Good/Base/Bad Cases

- Good: `harness init`, create a task, append an attempt, then `harness validate` passes.
- Base: `harness init` alone creates required directories and an empty task manifest.
- Bad: manually create an attempt for a missing task; `harness validate` must fail with an unknown task reference.

#### 6. Tests Required

- Unit test workspace initialization in a temp directory.
- Unit test `TaskSpec` append into `tasks.jsonl`.
- Unit test `AttemptRecord` creation under `raw/runs/<task-id>/`.
- Unit test validation failures for invalid tasks and dangling attempts.
- CLI smoke test covering init -> task create -> attempt append -> validate.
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
- Do validation errors name the bad path or record field?
- Are Chinese comments helpful for non-obvious Go/runtime boundaries without restating obvious assignments?
