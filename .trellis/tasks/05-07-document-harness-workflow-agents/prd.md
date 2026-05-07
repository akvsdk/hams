# PRD: Document Harness Workflow In AGENTS

## Goal

Add the final target Harness workflow Mermaid diagram to `AGENTS.md` so future AI coding assistants can see the intended runtime loop directly from the project instructions.

## What I Already Know

- User asked to write the Mermaid workflow into `AGENTS.md`.
- `AGENTS.md` has a Trellis-managed block at the top; project-specific Harness instructions live below `<!-- TRELLIS:END -->`.
- Edits must stay outside the Trellis-managed block.
- This task is documentation-only and must not change runtime behavior.

## Requirements

- Add a concise section under Harness project instructions.
- Include the final workflow Mermaid diagram.
- Preserve existing Trellis-managed content unchanged.
- Clarify that Trellis is only the development harness for this repo, not part of future Harness runtime workflow.

## Acceptance Criteria

- [x] `AGENTS.md` contains the final Harness workflow Mermaid diagram.
- [x] The diagram is outside the Trellis-managed block.
- [x] No runtime code is changed.
- [x] Trellis task context validation passes.

## Out Of Scope

- Runtime implementation.
- Promotion command implementation.
- Changes to `.trellis/workflow.md`.
- New sub-agent workflow.
