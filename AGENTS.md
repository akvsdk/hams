<!-- TRELLIS:START -->
# Trellis Instructions

These instructions are for AI assistants working in this project.

This project is managed by Trellis. The working knowledge you need lives under `.trellis/`:

- `.trellis/workflow.md` — development phases, when to create tasks, skill routing
- `.trellis/spec/` — package- and layer-scoped coding guidelines (read before writing code in a given layer)
- `.trellis/workspace/` — per-developer journals and session traces
- `.trellis/tasks/` — active and archived tasks (PRDs, research, jsonl context)

If a Trellis command is available on your platform (e.g. `/trellis:finish-work`, `/trellis:continue`), prefer it over manual steps. Not every platform exposes every command.

If you're using Codex or another agent-capable tool, additional project-scoped helpers may live in:
- `.agents/skills/` — reusable Trellis skills
- `.codex/agents/` — optional custom subagents

## Subagents

- ALWAYS wait for every spawned subagent to reach a terminal status before yielding, acting on partial results, or spawning followups.
  - On Codex, this means calling the `wait` tool with the subagent's thread id (requires `multi_agent_v2`). Do NOT infer completion from elapsed time.
  - On Claude Code / OpenCode, this means awaiting the Task/agent tool result before continuing.
- NEVER cancel or re-spawn a subagent that hasn't finished. If a subagent appears stuck, raise the wait timeout (Codex default 30s, max 1h) before judging it broken.
- Spawn subagents automatically when:
  - Parallelizable work (e.g., install + verify, npm test + typecheck, multiple tasks from plan)
  - Long-running or blocking tasks where a worker can run independently
  - Isolation for risky changes or checks

Managed by Trellis. Edits outside this block are preserved; edits inside may be overwritten by a future `trellis update`.

<!-- TRELLIS:END -->

# Harness Project Instructions

These instructions are project-specific and intentionally live outside the Trellis-managed block above.

## Runtime Stack

- Implement the Harness runtime in Go.
- Prefer the Go standard library for the first MVP slice unless a dependency removes substantial complexity.
- The Harness runtime must remain independent from Trellis runtime internals: do not import or shell out to `.trellis/scripts` from production Harness code.
- Trellis remains the development workflow for this repository only; `.harness/` is the Harness runtime workspace.

## Target Harness Workflow

Trellis is only the development harness for building this repository. The future Harness runtime workflow is local to each project `.harness/` workspace and should follow this record-first loop:

```mermaid
flowchart TD
    A["用户/AI 发起开发目标"] --> B["harness task create<br/>生成 TaskSpec"]

    B --> C["执行一次开发尝试<br/>Codex / Claude / 其他 backend"]
    C --> D["harness attempt append<br/>记录 AttemptRecord"]

    D --> E["harness judge append<br/>记录 JudgmentRecord"]
    E --> F{"结果是否满意？"}

    F -->|"否"| G["harness reflection append<br/>记录 ReflectionNote + lesson"]
    G --> H["沉淀经验到 .harness/wiki/lessons"]
    H --> C

    F -->|"是"| I{"是否发现可复用策略？"}

    I -->|"否"| Z["任务完成<br/>保留 task / attempt / judgment 轨迹"]

    I -->|"是"| J["harness policy append<br/>生成 PolicyCandidate"]
    J --> K["绑定 EvidenceRef<br/>attempt / judgment / reflection / lesson / doc"]

    K --> L["harness policy review<br/>生成 PolicyReviewSnapshot"]
    L --> M["冻结 candidate 当前评审输入"]

    M --> N["harness policy decide<br/>生成 PolicyGateDecision"]
    N --> O{"decision"}

    O -->|"reject"| P["保留拒绝记录<br/>candidate 不进入 stable"]
    O -->|"no_op"| Q["保留观察记录<br/>candidate 暂不变更"]
    O -->|"promote"| R["harness policy promote<br/>显式晋升"]

    R --> S["写入 stable 区<br/>例如 .harness/skills/stable"]
    R --> T["追加 Promotion / Rollout 记录"]

    S --> U["harness validate"]
    T --> U
    P --> U
    Q --> U
    Z --> U

    U --> V{"validate 通过？"}
    V -->|"否"| W["修复记录或引用问题"]
    W --> U
    V -->|"是"| X["提交 / 归档 / 进入下一轮任务"]
```

The core runtime chain is:

```text
Task -> Attempt -> Judgment -> Reflection -> PolicyCandidate -> ReviewSnapshot -> GateDecision -> Promotion
```

Promotion is a future explicit execution step; earlier records are audit artifacts and should not secretly mutate stable policy state.

## Memory System Design

Harness memory is local-first and file-first. Markdown, JSON/JSONL, and Git history are the source of truth; SQLite FTS/BM25, vector indexes, or graph indexes may be added later only as derived caches.

```mermaid
flowchart TD
    A["原始执行证据<br/>Attempt / Judgment / logs / refs"] --> B[".harness/raw<br/>append-only evidence"]
    B --> C["ReflectionNote<br/>失败模式、证据、lesson、scope"]
    C --> D[".harness/wiki/lessons<br/>可迁移经验"]

    B --> E["EvidenceRef<br/>repo-relative provenance"]
    D --> E
    E --> F["PolicyCandidate<br/>候选 prompt / skill / workflow / routing / schema"]
    F --> G[".harness/archive/policies<br/>candidate + reviews + decisions"]

    G --> H{"PolicyGateDecision"}
    H -->|"promote"| I[".harness/skills/stable<br/>稳定策略记忆"]
    H -->|"reject / no_op"| J["保留 archive<br/>不污染 stable"]

    D --> K["MemoryDelta<br/>记录 wiki/schema 变更来源和 hash"]
    I --> K
    K --> L[".harness/wiki<br/>人工可读长期记忆"]
    K --> M[".harness/schema<br/>机器可读协议和校验规则"]

    L --> N[".harness/wiki/index.md<br/>人工导航入口"]
    M --> O[".harness/state/manifests<br/>结构化 manifest"]

    N --> P["Derived indexes<br/>grep / SQLite FTS / vector / graph"]
    O --> P
    P --> Q["memory context<br/>注入下一次 task / attempt"]
    Q --> A
```

Memory boundaries:

- `.harness/raw` is append-only evidence and should not be rewritten as memory improves.
- `.harness/wiki` is curated human-readable long-term memory with source references.
- `.harness/schema` is machine-readable protocol memory for validation and adapters.
- `.harness/state/manifests` stores structured indexes over records, not hidden business logic.
- `.harness/archive/policies` stores candidate/review/decision history; only explicit promotion may write stable policy memory.
- Derived indexes must be rebuildable from local files and must never become the only source of truth.

## Go Code Style

- Optimize for readability and learnability before clever abstractions.
- Use small packages with clear ownership; avoid introducing a framework before the CLI and file protocol need it.
- Keep file writes deterministic and reviewable. Prefer explicit JSON/JSONL structs over ad hoc maps for stable records.
- Return errors with useful context. Avoid panics in normal CLI/runtime paths.
- Tests should use temporary directories and must not mutate the real `.harness/` workspace unless a command is explicitly intended to do so.

## Chinese Comments

- Write helpful Chinese comments for non-obvious Go concepts, Harness invariants, file layout decisions, validation rules, and error-handling trade-offs.
- Public Go types and functions that define runtime contracts should have doc comments.
- Avoid comments that only restate obvious code, such as assigning one field to another. Comments should explain why the code exists, what boundary it protects, or what future reader should not accidentally break.
