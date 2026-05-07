# Directory Structure

> How backend code is organized in this project.

---

## Overview

<!--
Document your project's backend directory structure here.

Questions to answer:
- How are modules/packages organized?
- Where does business logic live?
- Where are API endpoints defined?
- How are utilities and helpers organized?
-->

(To be filled by the team)

---

## Directory Layout

```
cmd/
└── harness/
    ├── main.go
    └── main_test.go
internal/
└── runtime/
    ├── runtime.go
    └── runtime_test.go
```

---

## Module Organization

- `cmd/harness/` owns CLI argument parsing, command routing, stdout/stderr behavior, and process exit behavior.
- `internal/runtime/` owns the Harness runtime model, `.harness/` file layout, JSON/JSONL persistence, validation, and tests for runtime behavior.
- Production Harness runtime code must not import or shell out to `.trellis/scripts`; Trellis is only the development workflow.
- Keep runtime packages standard-library-first until a dependency removes substantial complexity.

---

## Naming Conventions

- Use `cmd/<binary-name>/` for executable entrypoints.
- Use `internal/<domain>/` for non-public runtime packages.
- Keep persisted record type names aligned with `.harness/wiki/contracts/core-records.md`, e.g. `TaskSpec`, `AttemptRecord`, `JudgmentRecord`, `ReflectionNote`, `PolicyCandidate`, `PolicyReviewSnapshot`, and `PolicyGateDecision`.
- Keep JSON field names snake_case to match `.harness/` contracts.

---

## Examples

- `cmd/harness/main.go` is the first CLI entrypoint.
- `internal/runtime/runtime.go` is the first local file-based Harness runtime package.
