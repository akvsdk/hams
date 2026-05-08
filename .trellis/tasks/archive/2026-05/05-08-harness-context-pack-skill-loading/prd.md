# Harness context pack and skill loading

## Goal

Build the first Harness runtime slice for Context Pack / Skill Loading. Given a persisted `TaskSpec`, Harness should select relevant local memory and stable skills from `.harness/`, then write an auditable context pack file that can be handed to Codex, Claude, or `codeagent-wrapper`.

This task keeps Trellis strictly as the development workflow. Production Harness code must read only Harness runtime files and must not import or shell out to `.trellis/`.

## Problem Definition

Today Harness can create task, attempt, judgment, reflection, and policy records, but it does not yet produce the prompt/context material an execution backend would consume. The missing runtime boundary is a deterministic context builder:

- Input: a `TaskSpec` from `.harness/state/manifests/tasks.jsonl`
- Sources: `.harness/wiki`, `.harness/schema`, `.harness/skills/stable`, and structured manifests under `.harness/state/manifests`
- Output: a reviewable context pack file under `.harness/`

Skills must not silently or automatically affect execution. A stable skill only enters an attempt when the context builder explicitly selects and loads it into the context pack.

## Requirements

- Add a Harness CLI command to generate a context pack for an existing task.
- The command must identify the task by `task_id` and fail clearly when the task does not exist.
- The context builder must start from `TaskSpec` fields, especially `goal`, `constraints`, `workdir`, and `backend_role`.
- The generated pack must include:
  - task metadata
  - selected memory sources from `.harness/wiki`
  - selected schema/protocol sources from `.harness/schema`
  - explicitly loaded stable skills from `.harness/skills/stable`
  - manifest references or summaries needed by the backend prompt
  - enough provenance for each included source to be audited later
- The pack must be deterministic and reviewable in Git.
- The MVP may use simple file traversal and keyword/role matching. It must not introduce SQLite, vector search, graph search, or external indexing.
- The pack must be backend-neutral enough for Codex, Claude, and `codeagent-wrapper` consumers, even if the exact backend invocation happens later.
- Add validation coverage so malformed context packs or broken source references are caught by `harness validate`.
- Add focused tests using temporary directories.

## Acceptance Criteria

- `harness context build --task <task-id>` writes a context pack file into the local `.harness/` workspace.
- The pack references only local Harness runtime sources and contains no hidden Trellis dependency.
- The pack makes skill loading explicit: stable skill files appear only when selected by the builder and are listed with provenance.
- Running the command twice with unchanged inputs produces stable output except for intentionally documented generated metadata.
- `go test ./...` passes.
- `go build -o bin/harness ./cmd/harness` passes.
- `go run ./cmd/harness validate` passes.
- `python3 ./.trellis/scripts/task.py validate .trellis/tasks/05-08-harness-context-pack-skill-loading` passes.

## Out of Scope

- Do not run Codex, Claude, or `codeagent-wrapper`.
- Do not implement wrapper execution, attempt orchestration, streaming logs, or backend retries.
- Do not implement policy promotion or mutation of stable skills.
- Do not introduce SQLite FTS, vector indexes, graph indexes, or non-file source-of-truth state.
- Do not make Trellis files part of Harness runtime behavior.

## Technical Notes

- Existing record contracts live in `.harness/wiki/contracts/core-records.md`.
- The codeagent wrapper contract lives in `.harness/wiki/contracts/codeagent-wrapper-adapter.md`.
- Local-first memory constraints live in `.harness/wiki/decisions/local-first-memory.md`.
- CLI expectations live in `.harness/wiki/runbooks/local-harness-cli.md`.
- Runtime code is Go and should stay standard-library first unless a dependency removes substantial real complexity.
- File writes should remain deterministic and reviewable.
