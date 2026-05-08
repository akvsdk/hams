# Context Packs

This directory stores generated `ContextPack` JSON files.

Each pack is a reviewable backend input bundle derived from a `TaskSpec` plus explicitly selected `.harness/wiki`, `.harness/schema`, `.harness/skills/stable`, and manifest sources.

Stable skills do not activate by being present in `.harness/skills/stable`; they must appear in a generated pack as `kind=skill`.
