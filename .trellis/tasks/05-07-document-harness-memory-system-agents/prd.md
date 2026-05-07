# PRD: Document Harness Memory System In AGENTS

## Goal

Add the target Harness memory system design to `AGENTS.md` so future AI coding assistants understand how runtime records become durable, local, auditable memory.

## What I Already Know

- User asked to also reflect memory system design in `AGENTS.md`.
- `AGENTS.md` already contains the final runtime workflow Mermaid diagram outside the Trellis-managed block.
- `.harness/wiki/decisions/local-first-memory.md` defines local-first Markdown + Git + index + grep as the source-of-truth memory model.
- `.harness/wiki/contracts/core-records.md` defines `MemoryDelta`, `ReflectionNote`, policy candidates, review snapshots, and gate decisions.

## Requirements

- Add a concise memory system section to `AGENTS.md`.
- Include Mermaid showing source-of-truth layers and memory promotion flow.
- Make clear that `.harness/raw` is append-only evidence, `.harness/wiki` is curated human-readable memory, `.harness/schema` is machine-readable protocol, and optional SQLite/vector indexes are derived caches.
- Preserve the Trellis-managed block unchanged.

## Acceptance Criteria

- [x] `AGENTS.md` contains a memory system Mermaid diagram.
- [x] The section explains raw/wiki/schema/state/index roles.
- [x] The section states indexes are derived from local files, not source of truth.
- [x] No runtime code changes.
- [x] Trellis task context validation passes.

## Out Of Scope

- Implementing a memory index.
- Adding SQLite/vector search.
- Changing `.harness/` contracts.
