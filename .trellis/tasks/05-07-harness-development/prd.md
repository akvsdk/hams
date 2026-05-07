# Start Harness Development

## Goal

Start actual Harness development by turning the existing `.harness/` scaffold into the first local, file-based runtime slice. The first slice should prove that Harness can create durable records, append execution attempts, preserve raw artifacts, and validate its own workspace without depending on Trellis runtime, Cloudflare, vector search, model training, or a local `codeagent-wrapper` binary.

## What I already know

* `.harness/` is the future Harness workspace; `.trellis/` is only the development workflow for building this project.
* The previous task established the architecture source of truth in `deep-research-report.md` and `.harness/wiki/*`.
* MVP principle: artifact evolution first, weight/model evolution later.
* MVP excludes DPO/LoRA, judge distillation, ADAS execution, vector/graph databases, Cloudflare D1/KV, web dashboard, and automatic global skill publishing.
* Current `.harness/` contains docs and directory placeholders only; there is no runtime code, CLI, SQLite schema, or adapter implementation.
* `codeagent-wrapper` is currently an adapter contract, not a required local dependency.
* User confirmed the first runtime implementation should use Go, partly so the project can serve as a practical Go learning path.
* User requested detailed Chinese comments where helpful during development.
* User confirmed the default deployment model is one independent `.harness/` per project/repo.
* A future top-level orchestrator repository may manage multiple project harnesses, but that is explicitly not part of this task.

## Problem Definition

The repo has a good architecture scaffold but no executable Harness behavior. The first development step should create the smallest useful runtime that can:

1. Treat `.harness/` as a local source of truth.
2. Materialize core record contracts into machine-readable files.
3. Append immutable run/attempt artifacts.
4. Validate workspace structure and record shape.
5. Keep all Harness runtime state separate from Trellis task/session state.

## Proposed MVP Slice

Build a local CLI and file protocol for the Harness runtime.

### Candidate CLI

```bash
harness init
harness task create --goal "<goal>" --workdir <path>
harness attempt append --task <task-id> --summary "<summary>" --status <status>
harness validate
```

The exact executable shape can be adapted to the repo's chosen stack during implementation, but the first slice should remain local-first and deterministic.

### Candidate File Outputs

* `.harness/state/manifests/tasks.jsonl` or equivalent manifest.
* `.harness/raw/runs/<task-id>/<attempt-id>.json` for immutable attempt records.
* `.harness/wiki/incidents/` and `.harness/wiki/lessons/` remain available for later Reflexion output, but do not need full automation in the first slice.
* `.harness/state/sessions/` may record local CLI sessions if needed.

### Implementation Stack Options

Current local toolchains:

* Python 3.14.4 is available at `/usr/local/bin/python3`.
* Go 1.23.12 is available at `/usr/local/opt/go@1.23/libexec/bin/go`.
* Rust/Cargo 1.95.0 is available, but Rust is a stronger fit for a later library/runtime core than for the first thin CLI slice.

Python vs Go for this MVP:

| Option | Strength | Cost / Risk | Runtime implication |
|---|---|---|---|
| Python CLI | Fastest to implement; best for JSON/Markdown scripts; aligns with existing Trellis scripts; simple tests with stdlib/temp dirs | Requires Python on the target machine; packaging into a portable binary is possible but not the natural path | Running from source needs Python; no compile step |
| Go CLI | Produces a single native binary; easy distribution; fast startup; good stdlib for JSON/files/CLI; clean for future installation | Slightly more ceremony than Python for test fixtures and JSON shape evolution | Development needs Go; compiled binary runs without Go installed |

Decision: use Go for the Harness runtime CLI because Harness should eventually be a portable local binary independent of Trellis and Python. Keep scripts/tests simple and avoid framework dependencies.

### Role of the Go Binary

The Go binary does not replace the `.harness/` workflow. `.harness/` remains the source of truth for rules, contracts, memory, schema, runbooks, records, and future state. The binary is the first executable helper that makes a small part of that workflow reliable:

* It creates and validates files according to `.harness` contracts.
* It reduces manual JSON/JSONL/path mistakes.
* It can later become the automation entry point for wrapper execution, judge, Reflexion, SQLite indexing, and policy gates.
* First slice scope is only record creation, attempt append, and validation; not the full cognitive loop.

## Requirements

### R1. Runtime / Trellis Boundary

* Runtime code must not import or depend on `.trellis/scripts`.
* Runtime commands must write under `.harness/`, not `.trellis/workspace/` or `.trellis/tasks/`.
* Trellis can continue to manage development PRDs, context jsonl, checks, commits, and finish-work only.

### R2. Local-First Storage

* MVP uses Markdown/JSON/JSONL files and Git-friendly append patterns.
* SQLite is reserved for iteration 1 FTS/BM25 indexing, not required for the first runtime slice.
* Cloudflare D1/KV remains out of scope.
* This implementation targets one repo-local `.harness/` workspace, not a shared multi-project global store.

### R3. Core Records

* Implement machine-readable versions of at least:
  * `TaskSpec`
  * `AttemptRecord`
* Record fields must align with `.harness/wiki/contracts/core-records.md`.
* Records must include stable IDs and timestamps.
* Writes must be deterministic enough for tests and review.

### R4. Validation

* Provide a validation command or script that checks:
  * Required `.harness/` directories exist.
  * Task/attempt records are parseable.
  * Required record fields are present.
  * Attempts reference an existing task.
* Validation failures should be clear and actionable.

### R5. Tests

* Add tests for task creation, attempt append, invalid records, and workspace validation.
* Tests should use temporary directories and must not mutate the real `.harness/` workspace unless explicitly invoked by the developer.

### R6. Documentation

* Update `.harness/wiki/contracts/core-records.md` if the implemented fields sharpen the contract.
* Add or update a runbook for using the local CLI.
* Keep `.harness/wiki/roadmap/mvp-roadmap.md` aligned if scope changes.

### R7. Go Learning Support

* Runtime implementation should be idiomatic Go, but optimized for readability over cleverness.
* Add detailed Chinese comments around non-obvious Go concepts, file layout decisions, record validation, error handling, and CLI flow.
* Comments should explain intent, invariants, and trade-offs; avoid noisy line-by-line translation of obvious assignments.
* Public Go types and functions should have clear doc comments when they form part of the Harness runtime contract.
* Keep dependencies minimal so the developer can learn the standard library path first.

## Acceptance Criteria

* [x] A developer can initialize or validate a local Harness workspace.
* [x] A developer can create a `TaskSpec` record under `.harness/`.
* [x] A developer can append an `AttemptRecord` linked to that task.
* [x] Invalid or incomplete records are rejected by validation.
* [x] Runtime code has no dependency on `.trellis/`.
* [x] Tests cover success and failure cases.
* [x] Documentation explains the local workflow.
* [x] Go implementation includes useful Chinese comments for learning and maintenance.

## Definition of Done

* Tests pass.
* Lint/typecheck pass if the chosen stack defines those commands.
* `harness validate` or equivalent passes against the repo workspace.
* `.trellis/spec/` is updated only if implementation establishes reusable coding contracts.
* Work is committed before `trellis:finish-work`.

## Out of Scope

* `codeagent-wrapper` execution.
* Judge/meta-judge automation.
* Reflexion lesson generation from real failures.
* SQLite FTS/BM25.
* Cloudflare remote state.
* Vector/graph indexing.
* Web dashboard.
* ADAS candidate execution or policy promotion.
* Cross-project orchestrator or global shared harness registry.

## Open Questions

* None.

## Technical Notes

* Primary architecture source: `deep-research-report.md`.
* Workspace contract: `.harness/index.md`.
* Core records: `.harness/wiki/contracts/core-records.md`.
* Adapter boundary: `.harness/wiki/contracts/codeagent-wrapper-adapter.md`.
* MVP roadmap: `.harness/wiki/roadmap/mvp-roadmap.md`.
* Deployment model: each project owns its own `.harness/`; a future orchestrator may sit above multiple harness repos but does not replace repo-local memory and contracts.
